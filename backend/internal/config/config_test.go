package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestDatabaseWriterAddresses(t *testing.T) {
	passwordFile := filepath.Join(t.TempDir(), "password")
	if err := os.WriteFile(passwordFile, []byte("only-test-long-secret\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DB_PASSWORD_FILE", passwordFile)
	t.Setenv("DB_SSLMODE", "disable")
	t.Setenv("DB_PORT", "5444")
	t.Setenv("DB_HOST", "db-router, db-router-replica")
	dsn, err := databaseURL(false, false)
	if err != nil {
		t.Fatal(err)
	}
	config, err := pgconn.ParseConfig(dsn)
	if err != nil {
		t.Fatal("configured database addresses are not a valid pgx DSN")
	}
	if config.Host != "db-router" || config.Port != 5444 || len(config.Fallbacks) != 1 ||
		config.Fallbacks[0].Host != "db-router-replica" || config.Fallbacks[0].Port != 5444 ||
		config.ValidateConnect == nil {
		t.Fatal("database writer selection or fallback was not configured")
	}
	if _, err := databaseURL(true, false); err == nil {
		t.Fatal("unencrypted production PostgreSQL was accepted")
	}
	t.Setenv("DB_HOST", "db-router,")
	if _, err := databaseURL(false, false); err == nil {
		t.Fatal("empty fallback host was accepted")
	}
}
