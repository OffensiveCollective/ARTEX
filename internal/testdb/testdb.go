// Package testdb gives each test package its own PostgreSQL database.
//
// Why: every package of the suite shared one database (`ARTEX_PG_DSN`). Packages
// already serialise on an advisory lock, so they do not overlap — but state still
// accumulates between packages and, worse, between runs of the same package.
// `TestCompanyScopeAttribution` is the clearest example: it passes on an empty
// database and fails on the second run ("pre-scope asset should be unattributed,
// got 93"). The CI therefore reported failures that depended on what had run
// before, not on the code under test.
//
// The fix is a database per package, reset at the start of each run:
//
//	db:     artex_test_db
//	server: artex_test_server
//	agent:  artex_test_agent
//
// When the server does not allow CREATE DATABASE (managed PostgreSQL, restricted
// role), Isolate falls back to resetting the schema of the configured database, so
// a run still starts from a clean slate instead of adding a failure.
package testdb

import (
	"database/sql"
	"fmt"
	"hash/fnv"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/Autumn-27/artex/config"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// EnvDSN is the variable the application reads for its database connection.
const EnvDSN = "ARTEX_PG_DSN"

var unsafeName = regexp.MustCompile(`[^a-z0-9_]+`)

// SanitizeName turns a package path into a safe PostgreSQL identifier fragment:
// lowercase, ASCII, underscores, no leading digit, max 40 chars.
func SanitizeName(pkg string) string {
	s := strings.ToLower(strings.TrimSpace(pkg))
	s = strings.ReplaceAll(s, "/", "_")
	s = strings.ReplaceAll(s, "-", "_")
	s = unsafeName.ReplaceAllString(s, "_")
	s = strings.Trim(s, "_")
	if s == "" {
		s = "pkg"
	}
	if s[0] >= '0' && s[0] <= '9' {
		s = "p" + s
	}
	if len(s) > 40 {
		s = s[:40]
	}
	return s
}

// DatabaseName is the database a package should use, derived from the base name
// so two configurations that point at different servers stay separate.
func DatabaseName(baseDB, pkg string) string {
	baseDB = strings.TrimSpace(baseDB)
	suffix := SanitizeName(pkg)
	if baseDB == "" {
		return "artex_test_" + suffix
	}
	return SanitizeName(baseDB) + "_test_" + suffix
}

// PackageDSN rewrites a DSN so it points at the package's own database.
func PackageDSN(dsn, pkg string) (string, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", fmt.Errorf("testdb: cannot parse DSN: %w", err)
	}
	baseDB := strings.TrimPrefix(u.Path, "/")
	u.Path = "/" + DatabaseName(baseDB, pkg)
	return u.String(), nil
}

// adminDSN points at the maintenance database on the same server, which is what
// CREATE DATABASE has to run from.
func adminDSN(dsn string) (string, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", err
	}
	u.Path = "/postgres"
	return u.String(), nil
}

// Isolate prepares a clean database for the calling package and publishes it
// through ARTEX_PG_DSN so every existing test helper picks it up unchanged.
// It returns the DSN it configured. Failures are reported, never fatal: a package
// without a database keeps its previous behaviour (tests that need PG skip).
func Isolate(pkg string) (string, error) {
	base, _, err := config.PostgresDSN()
	if err != nil || strings.TrimSpace(base) == "" {
		return "", err
	}
	isolated, err := PackageDSN(base, pkg)
	if err != nil {
		return "", err
	}
	if err := os.Setenv(EnvDSN, isolated); err != nil {
		return "", err
	}
	target, _ := url.Parse(isolated)
	targetDB := strings.TrimPrefix(target.Path, "/")
	if err := ensureDatabase(base, targetDB); err != nil {
		// No CREATE DATABASE permission: fall back to the configured database and
		// still reset its schema, so the run starts clean.
		_ = os.Setenv(EnvDSN, base)
		_ = resetSchema(base)
		return base, nil
	}
	if err := resetSchema(isolated); err != nil {
		return isolated, err
	}
	return isolated, nil
}

// ensureDatabase creates the target database when it does not exist yet.
func ensureDatabase(baseDSN, dbName string) error {
	admin, err := adminDSN(baseDSN)
	if err != nil {
		return err
	}
	conn, err := sql.Open("pgx", admin)
	if err != nil {
		return err
	}
	defer conn.Close()
	var exists bool
	if err := conn.QueryRow(`SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname=$1)`, dbName).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	_, err = conn.Exec(`CREATE DATABASE ` + quoteIdent(dbName))
	return err
}

// resetSchema drops every object the tests may have left behind. The application
// re-applies db/schema.sql on open, so the next connection finds a fresh database
// with the current schema.
func resetSchema(dsn string) error {
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.Ping(); err != nil {
		return err
	}
	if _, err := conn.Exec(`DROP SCHEMA IF EXISTS public CASCADE`); err != nil {
		return err
	}
	_, err = conn.Exec(`CREATE SCHEMA public`)
	return err
}

// quoteIdent escapes an identifier used in CREATE DATABASE, which cannot take a
// bind parameter.
func quoteIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}
