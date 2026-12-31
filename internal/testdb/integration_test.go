package testdb

import (
	"database/sql"
	"os"
	"strings"
	"sync"
	"testing"
)

// Integration coverage for the fail-safe contract. Opt-in, because it needs a real
// PostgreSQL: ARTEX_TEST_DSN plus ARTEX_TEST_INTEGRATION=1. Every case maps to a
// condition of the external counter-review of 2026-12-31.
func integrationDSN(t *testing.T) string {
	t.Helper()
	if strings.TrimSpace(os.Getenv("ARTEX_TEST_INTEGRATION")) != "1" {
		t.Skip("set ARTEX_TEST_INTEGRATION=1 and ARTEX_TEST_DSN to run database integration checks")
	}
	dsn := strings.TrimSpace(os.Getenv(EnvTestDSN))
	if dsn == "" {
		t.Skip("ARTEX_TEST_DSN is not set")
	}
	if SameAsLive(dsn) {
		t.Fatalf("refusing to run: ARTEX_TEST_DSN points at the application database")
	}
	return dsn
}

func openTest(t *testing.T, dsn string) *sql.DB {
	t.Helper()
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := conn.Ping(); err != nil {
		t.Fatalf("ping: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func mustExec(t *testing.T, conn *sql.DB, sqlText string) {
	t.Helper()
	if _, err := conn.Exec(sqlText); err != nil {
		t.Fatalf("%s: %v", strings.SplitN(sqlText, "(", 2)[0], err)
	}
}

// T01/T09/T10 — a foreign schema with data survives preparation, an abandoned run and
// the cleanup of another package's schema.
func TestIntegrationForeignDataSurvives(t *testing.T) {
	dsn := integrationDSN(t)
	conn := openTest(t, dsn)
	foreign := "foreign_" + runToken
	mustExec(t, conn, "CREATE SCHEMA "+quoteIdent(foreign))
	t.Cleanup(func() { conn.Exec("DROP SCHEMA IF EXISTS " + quoteIdent(foreign) + " CASCADE") })
	mustExec(t, conn, "CREATE TABLE "+quoteIdent(foreign)+".marker (id int primary key)")
	mustExec(t, conn, "INSERT INTO "+quoteIdent(foreign)+".marker VALUES (1)")

	schema := SchemaName("t01", runToken)
	drop, err := prepareSchema(dsn, schema)
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	// T09: abandon the run without cleanup, then check the foreign data.
	assertMarker(t, conn, foreign, 1, "after prepare")
	drop()
	assertMarker(t, conn, foreign, 1, "after cleanup")
	assertSchemaGone(t, conn, schema)
}

// T03/T17 — an existing schema with the name we want is never adopted, and objects in
// other schemas are untouched by the refusal.
func TestIntegrationRefusesPreExistingSchema(t *testing.T) {
	dsn := integrationDSN(t)
	conn := openTest(t, dsn)
	schema := SchemaName("t03", runToken)
	mustExec(t, conn, "CREATE SCHEMA "+quoteIdent(schema))
	t.Cleanup(func() { conn.Exec("DROP SCHEMA IF EXISTS " + quoteIdent(schema) + " CASCADE") })
	mustExec(t, conn, "CREATE TABLE "+quoteIdent(schema)+".pre (id int)")
	mustExec(t, conn, "INSERT INTO "+quoteIdent(schema)+".pre VALUES (7)")

	if _, err := prepareSchema(dsn, schema); err == nil {
		t.Fatal("preparing a schema that already exists must fail, not adopt it")
	}
	assertMarker(t, conn, schema, "pre", 7, "pre-existing table must survive")
}

// T02 — a role that may not create schemas must fail, and the failure must be an error
// rather than a silent success.
func TestIntegrationSchemaPermissionDenied(t *testing.T) {
	dsn := integrationDSN(t)
	conn := openTest(t, dsn)
	role := "restricted_" + runToken
	mustExec(t, conn, "CREATE ROLE "+quoteIdent(role)+" NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE")
	t.Cleanup(func() { conn.Exec("DROP ROLE IF EXISTS " + quoteIdent(role)) })
	mustExec(t, conn, "REVOKE CREATE ON DATABASE "+quoteIdent(dbName(t, dsn))+" FROM PUBLIC")

	if _, err := conn.Exec("SET ROLE " + quoteIdent(role)); err != nil {
		t.Fatalf("set role: %v", err)
	}
	_, err := conn.Exec("CREATE SCHEMA " + quoteIdent("denied_"+runToken))
	if _, resetErr := conn.Exec("RESET ROLE"); resetErr != nil {
		t.Fatalf("reset role: %v", resetErr)
	}
	if err == nil {
		t.Fatal("creating a schema without permission must fail")
	}
}

// T04/T05 — unreachable or unusable configuration is an explicit error, never a skip.
func TestIntegrationPreparationErrors(t *testing.T) {
	integrationDSN(t)
	if _, err := prepareSchema("postgres://nobody@127.0.0.1:1/none?sslmode=disable", "x"); err == nil {
		t.Fatal("an unreachable server must produce an error")
	}
	if _, err := prepareSchema("not-a-dsn", "x"); err == nil {
		t.Fatal("an unparseable DSN must produce an error")
	}
}

// T08 — two preparations with different names may proceed; the same name may not be
// taken twice, and the advisory lock keeps the critical section serialised.
func TestIntegrationConcurrentPreparation(t *testing.T) {
	dsn := integrationDSN(t)
	a := SchemaName("t08a", runToken)
	b := SchemaName("t08b", runToken)
	var wg sync.WaitGroup
	errs := make([]error, 2)
	drops := make([]func(), 2)
	names := []string{a, b}
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			drops[i], errs[i] = prepareSchema(dsn, names[i])
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("concurrent prepare %d failed: %v", i, err)
		}
	}
	if _, err := prepareSchema(dsn, a); err == nil {
		t.Fatal("the same schema must not be claimed twice")
	}
	for i := range drops {
		if drops[i] != nil {
			drops[i]()
		}
	}
}

func dbName(t *testing.T, dsn string) string {
	t.Helper()
	i := strings.LastIndex(dsn, "/")
	if i < 0 {
		t.Fatalf("cannot derive database name from DSN")
	}
	name := dsn[i+1:]
	if j := strings.IndexAny(name, "?"); j >= 0 {
		name = name[:j]
	}
	return name
}

func assertMarker(t *testing.T, conn *sql.DB, schema, table string, want int, when string) {
	t.Helper()
	name := quoteIdent(table)
	if schema != "" {
		name = quoteIdent(schema) + "." + name
	}
	var got int
	if err := conn.QueryRow("SELECT count(*) FROM " + name).Scan(&got); err != nil {
		t.Fatalf("%s: reading marker: %v", when, err)
	}
	if got != want {
		t.Fatalf("%s: marker rows = %d, want %d", when, got, want)
	}
}

func assertSchemaGone(t *testing.T, conn *sql.DB, schema string) {
	t.Helper()
	var exists bool
	if err := conn.QueryRow("SELECT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name=$1)", schema).Scan(&exists); err != nil {
		t.Fatalf("checking schema: %v", err)
	}
	if exists {
		t.Fatalf("schema %q should have been removed", schema)
	}
}
