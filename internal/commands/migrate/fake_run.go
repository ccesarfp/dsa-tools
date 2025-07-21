package migrate

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"ccesarfp.com/dsa-tools/internal/utils"
	_ "github.com/go-sql-driver/mysql"
)

// FakeRun marks the SQL migrations in the directory as applied, without executing them.
func FakeRun() error {
	err := utils.LoadEnvFile(".env")
	if err != nil {
		fmt.Println("Warning: could not load .env file:", err)
	}

	fsFlag := flag.NewFlagSet("migrate:fake-run", flag.ExitOnError)
	path := fsFlag.String("path", "", "Path to directory containing .sql migration files")
	fsFlag.StringVar(path, "p", "", "Shorthand for --path")
	dsnFlag := fsFlag.String("dsn", "", "MySQL DSN (overrides env vars)")
	fsFlag.StringVar(dsnFlag, "d", "", "Shorthand for --dsn")

	err = fsFlag.Parse(os.Args[2:])
	if err != nil {
		return err
	}

	if *path == "" {
		fmt.Println("You must provide a path to migration files with --path or -p")
		fsFlag.Usage()
		os.Exit(1)
	}

	dsn, err := utils.BuildMySQLDSN(*dsnFlag)
	if err != nil {
		return err
	}

	db, err := utils.OpenMySQL(dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	err = utils.EnsureMigrationsTable(db, true)
	if err != nil {
		return err
	}

	// Get already applied migrations
	applied := map[string]bool{}
	rows, err := db.Query("SELECT filename FROM migrations")
	if err != nil {
		return fmt.Errorf("failed to query migrations: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var fname string
		if err := rows.Scan(&fname); err != nil {
			return err
		}
		applied[fname] = true
	}

	// Walk recursively to find .sql files
	var files []string
	err = filepath.WalkDir(*path, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".sql") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to walk directory: %w", err)
	}

	fmt.Println(strings.Repeat("-", 60))
	if len(files) == 0 {
		fmt.Printf("No .sql files found in %s\n", *path)
		fmt.Println(strings.Repeat("-", 60))
		return nil
	}

	var inserted int
	for _, file := range files {
		base := filepath.Base(file)
		if applied[base] {
			fmt.Printf("\033[90m[SKIP]\033[0m %s (already registered)\n", base)
			continue
		}
		fmt.Printf("\033[33mMigrating:\033[0m %s\n", base)
		_, err := db.Exec("INSERT INTO migrations (filename) VALUES (?)", base)
		if err != nil {
			return fmt.Errorf("failed to insert fake migration for %s: %w", base, err)
		}
		fmt.Printf("\033[32mMigrated:\033[0m %s (fake)\n", base)
		inserted++
	}

	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("Fake migrations registered: %d\n", inserted)
	fmt.Println(strings.Repeat("-", 60))

	return nil
}
