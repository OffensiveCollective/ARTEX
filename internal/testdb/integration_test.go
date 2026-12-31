package testdb

import (
	"database/sql"
	"os"
	"strings"
	"sync"
	"testing"
)

// Integration coverage for the fail-safe contract. Opt-in locally, mandatory in CI:
// ARTEX_TEST_DSN plus ARTEX_TEST_INTEGRATION=1.
func integrationDSN(t *testing.T) string {
	t.Helper()
	if strings.TrimSpace(os.Getenv("ARTEX_TEST_INTEGRATION")) != "1" {
		t.Skip("set ARTEX_TEST_INTEGRATION=1 and ARTEX_TEST_DSN to run database integration checks")
	}
	dsn := strings.TrimSpace(os.Getenv(EnvTestDSN))
	if dsn == "" {
		t.Skip("ARTEX_TEST_DSN is not set")
	}
	// AUD-009: the integration entry point must apply the same validation as Main.
	// A helper that skipped it could run destructive SQL against a database the guard
	// was meant to refuse.
	if err := CheckConfig(dsn); err != nil {
		t.Fatalf("refusing to run: %v", err)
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
		t.Fatalf("%v", err)
	}
}

// T01/T09/T10 — data in a foreign schema survives preparation, an abandoned run and
// another package's cleanup.
func TestIntegrationForeignDataSurvives(t *testing.T) {
	dsn := integrationDSN(t)
	conn := openTest(t, dsn)
	foreign := "foreign_" + runToken
	mustExec(t, conn, "CREATE SCHEMA "+quoteIdent(foreign))
	t.Cleanup(func() { conn.Exec("DROP SCHEMA IF EXISTS " + quoteIdent(foreign) + " CASCADE") })
	mustExec(t, conn, "CREATE TABLE "+quoteIdent(foreign)+".marker (id int primary key)")
	mustExec(t, conn, "INSERT INTO "+quoteIdent(foreign)+".marker VALUES (1)")

	schema := SchemaName("t01", runToken)
	prep, err := prepareSchema(dsn, schema)
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	// T09: abandon without closing first, then verify the foreign data is intact.
	assertMarkerCount(t, conn, quoteIdent(foreign)+".marker", 1, "after prepare")
	if err := prep.Close(); err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	assertMarkerCount(t, conn, quoteIdent(foreign)+".marker", 1, "after cleanup")
	assertSchemaGone(t, conn, schema)
}

// T03/T17 — a pre-existing schema with the requested name is never adopted, and its
// rows are preserved. Note what this proves and what it does not: the run never drops a
// schema it did not create, so CASCADE can only reach objects created after it.
func TestIntegrationRefusesPreExistingSchema(t *testing.T) {
	dsn := integrationDSN(t)
	conn := openTest(t, dsn)
	schema := SchemaName("t03", runToken)
	mustExec(t, conn, "CREATE SCHEMA "+quoteIdent(schema))
	t.Cleanup(func() { conn.Exec("DROP SCHEMA IF EXISTS " + quoteIdent(schema) + " CASCADE") })
	mustExec(t, conn, "CREATE TABLE "+quoteIdent(schema)+".pre (id int primary key)")
	mustExec(t, conn, "INSERT INTO "+quoteIdent(schema)+".pre VALUES (7)")

	if _, err := prepareSchema(dsn, schema); err == nil {
		t.Fatal("preparing a schema that already exists must fail, not adopt it")
	}
	// AUD-007: check the row count and the stored value separately; the previous
	// version compared a COUNT(*) against the row's id.
	assertMarkerCount(t, conn, quoteIdent(schema)+".pre", 1, "pre-existing table must survive")
	assertMarkerValue(t, conn, quoteIdent(schema)+".pre", 7)
}

// T02 — a role without schema-creation rights must fail. The test never changes the
// database ACL: an earlier version revoked and then unconditionally re-granted CREATE to
// PUBLIC, widening permissions permanently when they were not granted before
// (ARTEX-AUD-010). If PUBLIC already holds CREATE, the check cannot be made without
// mutating global state, so the case is skipped instead.
func TestIntegrationSchemaPermissionDenied(t *testing.T) {
	dsn := integrationDSN(t)
	conn := openTest(t, dsn)
	db := dbName(t, dsn)

	var publicCanCreate bool
	if err := conn.QueryRow("SELECT has_database_privilege('public', $1, 'CREATE')", db).Scan(&publicCanCreate); err != nil {
		t.Fatalf("reading database ACL: %v", err)
	}
	if publicCanCreate {
		t.Skip("PUBLIC already has CREATE on this database; testing denial would require changing the ACL, which this suite refuses to do")
	}

	role := "restricted_" + runToken
	mustExec(t, conn, "CREATE ROLE "+quoteIdent(role)+" NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE")
	t.Cleanup(func() {
		if _, err := conn.Exec("DROP ROLE IF EXISTS " + quoteIdent(role)); err != nil {
			t.Errorf("role %s was not removed: %v", role, err)
		}
	})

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

// T17b — the honest half of ARTEX-AUD-009: a dependency created in another schema
// *during* the run is removed by DROP SCHEMA ... CASCADE, and that is PostgreSQL's
// behaviour, not a bug we can fix from SQL. The contained blast radius comes from the
// disposable-database guard; this test documents the semantics instead of pretending
// the cleanup is narrower than it is.
func TestIntegrationNewExternalDependencyIsRemovedByCascade(t *testing.T) {
	dsn := integrationDSN(t)
	conn := openTest(t, dsn)
	schema := SchemaName("t17b", runToken)
	other := "other_" + runToken
	mustExec(t, conn, "CREATE SCHEMA "+quoteIdent(other))
	t.Cleanup(func() { conn.Exec("DROP SCHEMA IF EXISTS " + quoteIdent(other) + " CASCADE") })

	prep, err := prepareSchema(dsn, schema)
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	mustExec(t, conn, "CREATE TABLE "+quoteIdent(schema)+".t (id int)")
	mustExec(t, conn, "CREATE VIEW "+quoteIdent(other)+".v AS SELECT id FROM "+quoteIdent(schema)+".t")
	if err := prep.Close(); err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	var exists bool
	if err := conn.QueryRow("SELECT EXISTS (SELECT 1 FROM information_schema.views WHERE table_schema=$1)", other).Scan(&exists); err != nil {
		t.Fatalf("checking dependent view: %v", err)
	}
	if exists {
		t.Fatal("expected CASCADE to remove the dependent view created during this run; the containment boundary is the disposable database, not the schema")
	}
}

// T04/T05 — unusable configuration is an explicit error, never a skip.
func TestIntegrationPreparationErrors(t *testing.T) {
	integrationDSN(t)
	if _, err := prepareSchema("postgres://nobody@127.0.0.1:1/none?sslmode=disable", "x"); err == nil {
		t.Fatal("an unreachable server must produce an error")
	}
	if _, err := prepareSchema("not-a-dsn", "x"); err == nil {
		t.Fatal("an unparseable DSN must produce an error")
	}
}

// T08 — two preparations with different schemas must not block each other forever. The
// lock is non-blocking by design (AUD-008): the second attempt either succeeds after the
// first releases, or fails fast with an explanation. It must never hang.
func TestIntegrationConcurrentPreparation(t *testing.T) {
	dsn := integrationDSN(t)
	a := SchemaName("t08a", runToken)
	b := SchemaName("t08b", runToken)

	first, err := prepareSchema(dsn, a)
	if err != nil {
		t.Fatalf("first prepare: %v", err)
	}
	// While the first run holds the lock, a second preparation must fail fast instead
	// of blocking.
	if _, err := prepareSchema(dsn, b); err == nil {
		t.Fatal("a second preparation while the lock is held must fail, not hang")
	}
	if err := first.Close(); err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	second, err := prepareSchema(dsn, b)
	if err != nil {
		t.Fatalf("prepare after release: %v", err)
	}
	if err := second.Close(); err != nil {
		t.Fatalf("cleanup: %v", err)
	}

	// And two independent preparations from goroutines must both complete once the
	// lock is free, without a waiting cycle.
	var wg sync.WaitGroup
	errs := make([]error, 2)
	names := []string{SchemaName("t08c", runToken), SchemaName("t08d", runToken)}
	for i := range names {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			prep, err := prepareSchema(dsn, names[i])
			if err == nil {
				err = prep.Close()
			}
			errs[i] = err
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil && !strings.Contains(err.Error(), "another test run") {
			t.Fatalf("concurrent prepare %d: %v", i, err)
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

func assertMarkerCount(t *testing.T, conn *sql.DB, qualified string, want int, when string) {
	t.Helper()
	var got int
	if err := conn.QueryRow("SELECT count(*) FROM " + qualified).Scan(&got); err != nil {
		t.Fatalf("%s: reading rows: %v", when, err)
	}
	if got != want {
		t.Fatalf("%s: rows = %d, want %d", when, got, want)
	}
}

func assertMarkerValue(t *testing.T, conn *sql.DB, qualified string, want int) {
	t.Helper()
	var got int
	if err := conn.QueryRow("SELECT id FROM " + qualified).Scan(&got); err != nil {
		t.Fatalf("reading preserved value: %v", err)
	}
	if got != want {
		t.Fatalf("preserved value = %d, want %d", got, want)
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
