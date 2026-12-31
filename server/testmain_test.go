package server

import (
	"os"
	"testing"

	"github.com/Autumn-27/artex/internal/testdb"
)

// TestMain delegates database selection to internal/testdb: tests only ever run
// against ARTEX_TEST_DSN, inside a schema this package owns, and any preparation
// failure aborts the run instead of being downgraded to a skip.
func TestMain(m *testing.M) {
	os.Exit(testdb.Main("server", m))
}
