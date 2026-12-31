// Package testdb decides which database the DB-backed test suites may touch.
//
// Two incidents shaped this design:
//
//  1. The suites used to resolve the same DSN as the running application, so
//     `go test ./...` could mutate live data (the reference implementation,
//     scopeweaver, records 250 fixture rows written into production on 2026-10-13).
//  2. An earlier version of this package, on failing to CREATE DATABASE, fell back
//     to the *configured* database and dropped its public schema. An external audit
//     (ARTEX-AUD-001/002/005, counter-review 2026-12-31) reproduced that as data
//     loss plus a swallowed error, and showed that `DROP SCHEMA ... CASCADE` can
//     also remove dependent objects outside the dropped schema.
//
// The rules below are narrow and every one of them fails closed:
//
//   - Only ARTEX_TEST_DSN may point the suites at a database. When it is unset the
//     suites run without one and the application DSN is redirected to a dead
//     endpoint, so a test that resolves it anyway fails instead of reaching live data.
//   - A test DSN resolving to the same host/port/database as the application aborts
//     the run.
//   - Nothing pre-existing is ever dropped. Each run creates a schema whose name
//     carries a per-process random token, so it cannot collide with a previous run,
//     and removes exactly that schema afterwards. If the schema already exists the
//     run aborts instead of reusing it.
//   - Preparation and cleanup run under the same advisory lock the suites already
//     use, so two runs cannot prepare or clean the same database concurrently.
//   - Any preparation failure is fatal. It is never downgraded to a skip: a suite
//     that skips everything still reports success.
package testdb

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/config"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	// EnvTestDSN is the only variable that may point the suites at a database. It must
	// name a throwaway database controlled by the operator, with credentials that can
	// create a schema in it and nothing else.
	EnvTestDSN = "ARTEX_TEST_DSN"
	// appDSNKeys are the variables the application reads. They are redirected at the
	// test schema (or poisoned when there is no test DSN) so code under test cannot
	// quietly fall back to the application database.
	appDSNKeys = "ARTEX_PG_DSN"
	// deadDSN fails immediately: unix socket inside a directory that cannot exist.
	deadDSN = "postgres:///artex_test_disabled?host=/nonexistent-artex-testdb"
	// advisoryLockKey serialises preparation and cleanup across suites.
	advisoryLockKey = 7337741002
	// maxIdentifierBytes is PostgreSQL's NAMEDATALEN-1; longer names are truncated by
	// the server, which can silently collapse two distinct names into one.
	maxIdentifierBytes = 63
)

var unsafeIdent = regexp.MustCompile(`[^a-z0-9_]+`)

// liveDSN is the application DSN captured at init, before any redirection, so the
// same-database guard cannot be defeated by changing the environment later.
var liveDSN = func() string {
	if v, _, err := config.PostgresDSN(); err == nil {
		return strings.TrimSpace(v)
	}
	return ""
}()

// runToken identifies this process. It makes the schema name unique per run, which is
// what allows "create fresh, drop only ours" instead of "drop and recreate".
var runToken = newRunToken()

func newRunToken() string {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		// Randomness is a safety property here: without it we cannot promise the schema
		// is new, so refuse to guess.
		panic("testdb: cannot generate a run token: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// SanitizeName turns a package path into a safe identifier fragment.
func SanitizeName(pkg string) string {
	s := strings.ToLower(strings.TrimSpace(pkg))
	s = strings.ReplaceAll(s, "/", "_")
	s = strings.ReplaceAll(s, "-", "_")
	s = unsafeIdent.ReplaceAllString(s, "_")
	s = strings.Trim(s, "_")
	if s == "" {
		s = "pkg"
	}
	if s[0] >= '0' && s[0] <= '9' {
		s = "p_" + s
	}
	return s
}

// SchemaName is the schema this run owns for a package: readable prefix plus the
// run token, inside PostgreSQL's identifier limit.
func SchemaName(pkg, token string) string {
	base := "t_" + SanitizeName(pkg)
	limit := maxIdentifierBytes - len(token) - 1
	if len(base) > limit {
		base = base[:limit]
	}
	return base + "_" + token
}

// SameAsLive reports whether dsn resolves to the same host, port and database the
// application uses. Credentials and parameters cannot hide the match.
func SameAsLive(dsn string) bool {
	if strings.TrimSpace(liveDSN) == "" {
		return false
	}
	test, err := pgconn.ParseConfig(dsn)
	if err != nil {
		return false
	}
	live, err := pgconn.ParseConfig(liveDSN)
	if err != nil {
		return false
	}
	return strings.EqualFold(test.Host, live.Host) &&
		test.Port == live.Port &&
		strings.EqualFold(test.Database, live.Database)
}

// withSearchPath appends the schema so unqualified tables in the code under test land
// in the package schema. This is name resolution, not a permission boundary: the
// containment guarantee comes from the schema being new and owned by this run.
func withSearchPath(dsn, schema string) (string, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", fmt.Errorf("testdb: cannot parse test DSN: %w", err)
	}
	q := u.Query()
	opts := strings.TrimSpace(q.Get("options"))
	add := "-csearch_path=" + schema
	if opts == "" {
		opts = add
	} else {
		opts = opts + " " + add
	}
	q.Set("options", opts)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// Main is the shared body of the packages' TestMain: `os.Exit(testdb.Main("db", m))`.
//
// Without ARTEX_TEST_DSN the suite runs with no database (DB-backed tests skip) and
// the application DSN is poisoned. With it, the package gets a schema created for this
// run, and that schema is dropped afterwards — never anything else.
func Main(pkg string, m *testing.M) int {
	dsn := strings.TrimSpace(os.Getenv(EnvTestDSN))
	if dsn == "" {
		if err := os.Setenv(appDSNKeys, deadDSN); err != nil {
			fmt.Fprintf(os.Stderr, "testdb: cannot disable the application DSN: %v\n", err)
			return 1
		}
		return m.Run()
	}
	if SameAsLive(dsn) {
		fmt.Fprintln(os.Stderr, "testdb: ARTEX_TEST_DSN resolves to the application database; refusing to run")
		return 1
	}
	schema := SchemaName(pkg, runToken)
	cleanup, err := prepareSchema(dsn, schema)
	if err != nil {
		fmt.Fprintf(os.Stderr, "testdb: cannot prepare schema %q: %v\n", schema, err)
		return 1
	}
	defer cleanup()
	redirected, err := withSearchPath(dsn, schema)
	if err != nil {
		fmt.Fprintf(os.Stderr, "testdb: %v\n", err)
		return 1
	}
	for _, key := range strings.Split(appDSNKeys, ",") {
		if err := os.Setenv(strings.TrimSpace(key), redirected); err != nil {
			fmt.Fprintf(os.Stderr, "testdb: cannot redirect %s: %v\n", key, err)
			return 1
		}
	}
	if err := os.Setenv(EnvTestDSN, redirected); err != nil {
		fmt.Fprintf(os.Stderr, "testdb: cannot publish the package DSN: %v\n", err)
		return 1
	}
	code := m.Run()
	cleanup()
	return code
}

// prepareSchema creates a schema that provably did not exist and returns the function
// that removes exactly that schema. CREATE (not DROP+CREATE) is the point: if the name
// is taken, the run aborts rather than adopting someone else's objects.
func prepareSchema(dsn, schema string) (func(), error) {
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, err
	}
	// Preparation and cleanup are part of the critical section: two suites preparing
	// the same database must not interleave.
	if _, err := conn.Exec(`SELECT pg_advisory_lock($1)`, advisoryLockKey); err != nil {
		conn.Close()
		return nil, err
	}
	ident := quoteIdent(schema)
	if _, err := conn.Exec(`CREATE SCHEMA ` + ident); err != nil {
		conn.Exec(`SELECT pg_advisory_unlock($1)`, advisoryLockKey)
		conn.Close()
		return nil, fmt.Errorf("schema %s already exists or cannot be created: %w", schema, err)
	}
	drop := func() {
		_, _ = conn.Exec(`DROP SCHEMA IF EXISTS ` + ident + ` CASCADE`)
		_, _ = conn.Exec(`SELECT pg_advisory_unlock($1)`, advisoryLockKey)
		_ = conn.Close()
	}
	return drop, nil
}

// quoteIdent escapes an identifier; CREATE/DROP SCHEMA cannot take a bind parameter.
func quoteIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}
