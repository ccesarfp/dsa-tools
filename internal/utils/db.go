package utils

import (
	"database/sql"
	"fmt"
	"os"
)

// BuildMySQLDSN builds the DSN from environment variables or returns an error if required info is missing.
func BuildMySQLDSN(overrideDSN string) (string, error) {
	if overrideDSN != "" {
		return overrideDSN, nil
	}
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	if port == "" {
		port = "3306"
	}
	dbname := os.Getenv("DB_NAME")
	if user == "" || dbname == "" {
		return "", fmt.Errorf("DB_USER and DB_NAME must be set in environment or pass DSN via flag")
	}
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", user, pass, host, port, dbname), nil
}

// OpenMySQL opens a connection and pings, returning a ready-to-use *sql.DB.
func OpenMySQL(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}
	return db, nil
}

// EnsureMigrationsTable ensures the existence of the migration control table.
func EnsureMigrationsTable(db *sql.DB, unique bool) error {
	if db == nil {
		return fmt.Errorf("db is nil")
	}
	uniqueStr := ""
	if unique {
		uniqueStr = "UNIQUE"
	}
	query := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS migrations (
			id INT AUTO_INCREMENT PRIMARY KEY,
			filename TEXT NOT NULL %s,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
	`, uniqueStr)
	_, err := db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create/check migrations table: %w", err)
	}
	return nil
}
