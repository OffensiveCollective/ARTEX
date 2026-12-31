package testdb

import "testing"

// TestSanitizeName pins the identifier rules: CREATE DATABASE cannot take a bind
// parameter, so the name has to be safe by construction.
func TestSanitizeName(t *testing.T) {
	cases := map[string]string{
		"db":                 "db",
		"Server":             "server",
		"github.com/x/y":     "github_com_x_y",
		"agent-tool":         "agent_tool",
		"  spaced  ":         "spaced",
		"":                   "pkg",
		"9lives":             "p9lives",
		"a/b/c":              "a_b_c",
	}
	for in, want := range cases {
		if got := SanitizeName(in); got != want {
			t.Fatalf("SanitizeName(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestDatabaseNameKeepsPackagesApart is the property that matters: two packages
// must never resolve to the same database, and the base name must stay visible so
// two different servers cannot collide.
func TestDatabaseNameKeepsPackagesApart(t *testing.T) {
	a := DatabaseName("artex", "db")
	b := DatabaseName("artex", "server")
	if a == b {
		t.Fatalf("packages must not share a database: %q", a)
	}
	if DatabaseName("artex", "db") != a {
		t.Fatal("naming must be deterministic")
	}
	if DatabaseName("other", "db") == a {
		t.Fatal("different base databases must not collapse into one name")
	}
}

// TestPackageDSN rewrites only the database component and keeps the rest of the
// connection string untouched (host, port, credentials, sslmode).
func TestPackageDSN(t *testing.T) {
	got, err := PackageDSN("postgres://artex:secret@127.0.0.1:5433/artex?sslmode=disable", "db")
	if err != nil {
		t.Fatal(err)
	}
	want := "postgres://artex:secret@127.0.0.1:5433/artex_test_db?sslmode=disable"
	if got != want {
		t.Fatalf("PackageDSN = %q, want %q", got, want)
	}
}
