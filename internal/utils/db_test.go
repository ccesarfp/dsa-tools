package utils

import (
	"os"
	"testing"
)

func TestBuildMySQLDSN_FromEnv(t *testing.T) {
	os.Setenv("DB_USER", "foo")
	os.Setenv("DB_PASS", "bar")
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "3306")
	os.Setenv("DB_NAME", "baz")

	dsn, err := BuildMySQLDSN("")
	if err != nil {
		t.Errorf("BuildMySQLDSN() returned error: %v", err)
	}
	if dsn == "" {
		t.Error("BuildMySQLDSN() returned empty DSN")
	}
}

func TestBuildMySQLDSN_Override(t *testing.T) {
	dsn, err := BuildMySQLDSN("custom:dsn@tcp(localhost:3306)/dbname")
	if err != nil {
		t.Errorf("BuildMySQLDSN() override returned error: %v", err)
	}
	if dsn != "custom:dsn@tcp(localhost:3306)/dbname" {
		t.Errorf("BuildMySQLDSN() override did not return override value")
	}
}

func TestBuildMySQLDSN_MissingEnv(t *testing.T) {
	os.Unsetenv("DB_USER")
	os.Unsetenv("DB_NAME")
	_, err := BuildMySQLDSN("")
	if err == nil {
		t.Error("BuildMySQLDSN() should error if env missing")
	}
}

func TestOpenMySQL_Error(t *testing.T) {
	_, err := OpenMySQL("invalid:dsn@tcp(localhost:3306)/fail")
	if err == nil {
		t.Error("OpenMySQL() should error on invalid DSN")
	}
}

func TestEnsureMigrationsTable_Error(t *testing.T) {
	// Pass nil db to force error
	err := EnsureMigrationsTable(nil, true)
	if err == nil {
		t.Error("EnsureMigrationsTable() should error with nil db")
	}
}
