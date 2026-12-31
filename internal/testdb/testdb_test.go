package testdb

import (
	"strings"
	"testing"
)

// TestSanitizeName pins the identifier rules used for schema names.
func TestSanitizeName(t *testing.T) {
	cases := map[string]string{
		"db": "db", "Server": "server", "a/b": "a_b", "agent-tool": "agent_tool",
		"": "pkg", "9lives": "p_9lives",
	}
	for in, want := range cases {
		if got := SanitizeName(in); got != want {
			t.Fatalf("SanitizeName(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestSchemaNameIsShortAndDistinct is ARTEX-AUD-005: PostgreSQL truncates identifiers
// past 63 bytes, silently collapsing names, so the generated name must fit and stay
// distinct even for inputs that normalise identically.
func TestSchemaNameIsShortAndDistinct(t *testing.T) {
	long := strings.Repeat("very-long-package-path/", 8)
	a := SchemaName(long, "1234abcd")
	b := SchemaName(long+"-other", "1234abcd")
	if len(a) > maxIdentifierBytes || len(b) > maxIdentifierBytes {
		t.Fatalf("schema names must fit in %d bytes: %d, %d", maxIdentifierBytes, len(a), len(b))
	}
	// AUD-006: two packages whose names normalise to the same fragment must still get
	// different schemas, which the hash of the raw name guarantees.
	if SchemaName("a/b", "1234abcd") == SchemaName("a_b", "1234abcd") {
		t.Fatal("names that normalise identically must stay distinct")
	}
	if SchemaName("db", "1234abcd") == SchemaName("Db", "1234abcd") {
		t.Fatal("case differences must not collapse two packages into one schema")
	}
	if SchemaName("db", "1234abcd") != SchemaName("db", "1234abcd") {
		t.Fatal("schema naming must be deterministic")
	}
}

// TestSchemaNameUsesRunToken is the containment property: a run never reuses a schema
// name, so it can create (never adopt) and drop only its own.
func TestSchemaNameUsesRunToken(t *testing.T) {
	a := SchemaName("db", "aaaa1111")
	b := SchemaName("db", "bbbb2222")
	if a == b {
		t.Fatal("different runs must never share a schema name")
	}
	if !strings.HasSuffix(a, "_aaaa1111") {
		t.Fatalf("the run token must be visible in the name: %q", a)
	}
	if len(a) > maxIdentifierBytes {
		t.Fatalf("schema name too long: %d bytes", len(a))
	}
	if runToken == "" || len(runToken) != 8 {
		t.Fatalf("run token must be a fixed 8 hex characters, got %q", runToken)
	}
}

// TestSameAsLive is the guard that must fire before anything else: a test DSN pointing
// at the application database aborts the run (ARTEX-AUD-001).
func TestSameAsLive(t *testing.T) {
	old := liveDSN
	defer func() { liveDSN = old }()
	liveDSN = "postgres://artex:pw@127.0.0.1:5432/artex?sslmode=disable"

	if !SameAsLive("postgres://other:secret@127.0.0.1:5432/artex?sslmode=disable") {
		t.Fatal("same host/port/database with different credentials must be detected")
	}
	if SameAsLive("postgres://artex:pw@127.0.0.1:5433/artex") {
		t.Fatal("a different port is a different server")
	}
	if SameAsLive("postgres://artex:pw@127.0.0.1:5432/artex_test") {
		t.Fatal("a different database name must be accepted")
	}
	liveDSN = ""
	if SameAsLive("postgres://artex:pw@127.0.0.1:5432/artex") {
		t.Fatal("with no live DSN configured nothing can match it")
	}
}

// TestWithSearchPath keeps the rest of the DSN intact and forces the package schema.
// search_path is name resolution, not a permission boundary: containment comes from the
// schema being new and owned by this run.
func TestWithSearchPath(t *testing.T) {
	got, err := withSearchPath("postgres://artex:pw@127.0.0.1:5432/artex_test?sslmode=disable", "t_db_1234abcd")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "t_db_1234abcd") {
		t.Fatalf("search_path missing from DSN: %s", got)
	}
	if !strings.Contains(got, "sslmode=disable") {
		t.Fatalf("existing parameters must be preserved: %s", got)
	}
	if !strings.Contains(got, "/artex_test") {
		t.Fatalf("database must not change: %s", got)
	}
}

// TestRequireDisposableDatabase is the containment boundary for ARTEX-AUD-009: schema
// cleanup uses CASCADE, which can reach dependent objects in other schemas, so the
// suites refuse to run outside a database that declares itself disposable.
func TestRequireDisposableDatabase(t *testing.T) {
	if err := requireDisposableDatabase("postgres://u:p@127.0.0.1:5432/artex_test?sslmode=disable"); err != nil {
		t.Fatalf("a database ending in _test must be accepted: %v", err)
	}
	if err := requireDisposableDatabase("postgres://u:p@127.0.0.1:5432/artex?sslmode=disable"); err == nil {
		t.Fatal("a database that does not declare itself disposable must be refused")
	}
	t.Setenv("ARTEX_TEST_ALLOW_ANY_DB", "1")
	if err := requireDisposableDatabase("postgres://u:p@127.0.0.1:5432/artex?sslmode=disable"); err != nil {
		t.Fatalf("the explicit lab escape hatch must work: %v", err)
	}
}

// TestCheckConfigIsTheSingleGate pins that both entry points share one decision: the
// application database is refused, a database that does not declare itself disposable is
// refused, and only a disposable one is accepted (ARTEX-AUD-009 complement).
func TestCheckConfigIsTheSingleGate(t *testing.T) {
	old := liveDSN
	defer func() { liveDSN = old }()
	liveDSN = "postgres://artex:pw@127.0.0.1:5432/artex?sslmode=disable"

	if err := CheckConfig("postgres://artex:pw@127.0.0.1:5432/artex?sslmode=disable"); err == nil {
		t.Fatal("the application database must be refused")
	}
	if err := CheckConfig("postgres://u:p@127.0.0.1:5432/other?sslmode=disable"); err == nil {
		t.Fatal("a database without the disposable suffix must be refused")
	}
	if err := CheckConfig("postgres://u:p@127.0.0.1:5432/artex_test?sslmode=disable"); err != nil {
		t.Fatalf("a disposable database must be accepted: %v", err)
	}
	if err := CheckConfig(""); err == nil {
		t.Fatal("an empty DSN must be refused")
	}
}
