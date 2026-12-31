// Package testdb decides which database the DB-backed test suites may touch.
//
// Rules, all of them fail-closed:
//
//   - Only ARTEX_TEST_DSN may point the suites at a database. When it is unset the
//     suites run without one and the application DSN is redirected to a dead endpoint,
//     so a test that resolves it anyway fails instead of reaching live data.
//   - A test DSN resolving to the same host/port/database as the application aborts.
//   - Nothing pre-existing is ever dropped: the schema name carries a per-process
//     random token, it is created with CREATE SCHEMA (no DROP first), and if the name
//     is taken the run aborts instead of adopting someone else's objects.
//   - The name also carries a hash of the raw package name, so two packages that
//     sanitise to the same fragment never share a schema (AUD-006).
//   - Preparation takes a session-scoped advisory lock on a dedicated connection with
//     pg_try_advisory_lock, and fails fast when it is held; blocking on it deadlocked
//     the concurrency test (AUD-008).
//   - Cleanup runs on the same dedicated connection (a pooled sql.DB could execute it
//     on another connection, where the lock is not held), reports its errors, and runs
//     exactly once.
//   - Any preparation failure is fatal; it is never downgraded to a skip.
package testdb

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"hash/fnv"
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
	EnvTestDSN = "ARTEX_TEST_DSN"
	appDSNKeys = "ARTEX_PG_DSN"
	deadDSN    = "postgres:///artex_test_disabled?host=/nonexistent-artex-testdb"
	// advisoryLockKey serialises preparation and cleanup across suits and runs.
	advisoryLockKey    = 7337741002
	maxIdentifierBytes = 63
)

var unsafeIdent = regexp.MustCompile(`[^a-z0-9_]+`)

// liveDSN is the application DSN captured at init, before any redirection.
var liveDSN = func() string {
	if v, _, err := config.PostgresDSN(); err == nil {
		return strings.TrimSpace(v)
	}
	return ""
}()

// runToken identifies this process, so a schema name is never reused across runs.
var runToken = newRunToken()

func newRunToken() string {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		panic("testdb: cannot generate a run token: " + err.Error())
	}
	return hex.EncodeToString(b)
}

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

func shortHash(s string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return fmt.Sprintf("%08x", h.Sum32())
}

// SchemaName is `t_<sanitised>_<hash of the raw name>_<run token>`, capped to
// PostgreSQL's identifier limit. The hash is what keeps two packages that normalise to
// the same fragment apart; the token keeps runs apart.
func SchemaName(pkg, token string) string {
	base := "t_" + SanitizeName(pkg)
	suffix := "_" + shortHash(pkg) + "_" + token
	limit := maxIdentifierBytes - len(suffix)
	if len(base) > limit {
		base = base[:limit]
	}
	return base + suffix
}

// disposableSuffix is the marker a test database must carry. The schema cleanup uses
// DROP SCHEMA ... CASCADE, and CASCADE removes objects in *other* schemas that depend
// on ours (an audit reproduced this: a view created elsewhere over a table of the test
// schema was removed). That is inherent to PostgreSQL and cannot be prevented from SQL,
// so the containment boundary is the database itself: the suites only run against a
// database whose name says it is disposable, and that database must be dedicated to the
// lab, with no other users.
const disposableSuffix = "_test"

// requireDisposableDatabase refuses anything that does not look like a throwaway test
// database. ARTEX_TEST_ALLOW_ANY_DB=1 is the explicit escape hatch for a private lab.
func requireDisposableDatabase(dsn string) error {
	if strings.TrimSpace(os.Getenv("ARTEX_TEST_ALLOW_ANY_DB")) == "1" {
		return nil
	}
	cfg, err := pgconn.ParseConfig(dsn)
	if err != nil {
		return fmt.Errorf("testdb: cannot parse test DSN: %w", err)
	}
	if !strings.HasSuffix(strings.ToLower(cfg.Database), disposableSuffix) {
		return fmt.Errorf("testdb: database %q does not end in %q; refusing to run. Point ARTEX_TEST_DSN at a disposable database (for example artex_test) or set ARTEX_TEST_ALLOW_ANY_DB=1 in a private lab", cfg.Database, disposableSuffix)
	}
	return nil
}

// SameAsLive reports whether dsn resolves to the same host, port and database the
// application uses.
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

// CheckConfig is the single defensive validation applied to any DSN that the suites
// may use, whether it arrives through Main (the packages' TestMain) or through a direct
// helper such as the integration tests' own connection. Applying it in one place is the
// point: an entry point that skips it can run destructive SQL, which an audit
// demonstrated by pointing an integration helper at a database without the _test suffix.
//
// The suffix is a configuration check, not proof: it cannot establish that a database is
// disposable or exclusively ours. That is why the rule demands a database dedicated to
// the lab and documented as throwaway; the check only catches the obvious mistake.
func CheckConfig(dsn string) error {
	if strings.TrimSpace(dsn) == "" {
		return fmt.Errorf("testdb: empty DSN")
	}
	if SameAsLive(dsn) {
		return fmt.Errorf("testdb: the test DSN resolves to the application database; refusing to run")
	}
	return requireDisposableDatabase(dsn)
}

// Main is the shared body of the packages' TestMain.
func Main(pkg string, m *testing.M) int {
	dsn := strings.TrimSpace(os.Getenv(EnvTestDSN))
	if dsn == "" {
		if err := os.Setenv(appDSNKeys, deadDSN); err != nil {
			fmt.Fprintf(os.Stderr, "testdb: cannot disable the application DSN: %v\n", err)
			return 1
		}
		return m.Run()
	}
	if err := CheckConfig(dsn); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	schema := SchemaName(pkg, runToken)
	prep, err := prepareSchema(dsn, schema)
	if err != nil {
		fmt.Fprintf(os.Stderr, "testdb: cannot prepare schema %q: %v\n", schema, err)
		return 1
	}
	redirected, err := withSearchPath(dsn, schema)
	if err != nil {
		fmt.Fprintf(os.Stderr, "testdb: %v\n", err)
		prep.Close()
		return 1
	}
	for _, key := range strings.Split(appDSNKeys, ",") {
		if err := os.Setenv(strings.TrimSpace(key), redirected); err != nil {
			fmt.Fprintf(os.Stderr, "testdb: cannot redirect %s: %v\n", key, err)
			prep.Close()
			return 1
		}
	}
	if err := os.Setenv(EnvTestDSN, redirected); err != nil {
		fmt.Fprintf(os.Stderr, "testdb: cannot publish the package DSN: %v\n", err)
		prep.Close()
		return 1
	}
	code := m.Run()
	// Cleanup runs once, here, on the connection that owns the lock. Its failure is
	// reported and turns the run red: a suite that leaves its schema behind is a bug,
	// not a warning.
	if err := prep.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "testdb: cleanup failed: %v\n", err)
		if code == 0 {
			code = 1
		}
	}
	return code
}

// Preparation is the cleanup handle for a prepared schema.
type Preparation struct {
	conn   *sql.Conn
	schema string
	once   bool
}

// Close drops the schema created by this run and releases the lock. It is safe to call
// on a nil Preparation and only acts once.
func (p *Preparation) Close() error {
	if p == nil || p.once {
		return nil
	}
	p.once = true
	var firstErr error
	if _, err := p.conn.ExecContext(context.Background(), `DROP SCHEMA IF EXISTS `+quoteIdent(p.schema)+` CASCADE`); err != nil {
		firstErr = fmt.Errorf("drop schema %s: %w", p.schema, err)
	}
	if _, err := p.conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock($1)`, advisoryLockKey); err != nil && firstErr == nil {
		firstErr = fmt.Errorf("release advisory lock: %w", err)
	}
	if err := p.conn.Close(); err != nil && firstErr == nil {
		firstErr = fmt.Errorf("close connection: %w", err)
	}
	return firstErr
}

// prepareSchema creates a schema that provably did not exist, on a dedicated
// connection, holding a non-blocking advisory lock for the lifetime of the run.
func prepareSchema(dsn, schema string) (*Preparation, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	conn, err := db.Conn(context.Background())
	db.Close()
	if err != nil {
		return nil, err
	}
	var locked bool
	if err := conn.QueryRowContext(context.Background(), `SELECT pg_try_advisory_lock($1)`, advisoryLockKey).Scan(&locked); err != nil {
		conn.Close()
		return nil, fmt.Errorf("advisory lock: %w", err)
	}
	if !locked {
		conn.Close()
		return nil, fmt.Errorf("another test run is preparing this database (advisory lock %d is held)", advisoryLockKey)
	}
	if _, err := conn.ExecContext(context.Background(), `CREATE SCHEMA `+quoteIdent(schema)); err != nil {
		_, _ = conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock($1)`, advisoryLockKey)
		conn.Close()
		return nil, fmt.Errorf("schema %s already exists or cannot be created: %w", schema, err)
	}
	return &Preparation{conn: conn, schema: schema}, nil
}

func quoteIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}
