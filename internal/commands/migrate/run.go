package migrate

import (
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ccesarfp.com/dsa-tools/internal/utils"
	_ "github.com/go-sql-driver/mysql"
)

// Run executes the SQL migrations found in the specified directory.
func Run() error {
	err := utils.LoadEnvFile(".env")
	if err != nil {
		fmt.Println("Warning: could not load .env file:", err)
	}

	fs := flag.NewFlagSet("migrate:run", flag.ExitOnError)
	path := fs.String("path", "", "Path to directory containing .sql migration files")
	fs.StringVar(path, "p", "", "Shorthand for --path")
	dsnFlag := fs.String("dsn", "", "MySQL DSN (overrides env vars)")
	fs.StringVar(dsnFlag, "d", "", "Shorthand for --dsn")

	err = fs.Parse(os.Args[2:])
	if err != nil {
		return err
	}

	if *path == "" {
		return errors.New("You must provide a path to migration files with --path or -p")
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

	err, files := getFiles(path)
	if err != nil {
		return err
	}

	if err != nil {
		return fmt.Errorf("failed to walk directory: %w", err)
	}

	fmt.Println(strings.Repeat("-", 60))
	if len(files) == 0 {
		fmt.Printf("No .sql migration files found in path: %s\n", *path)
		fmt.Println(strings.Repeat("-", 60))
		return nil
	}

	err, applied := getAppliedMigrations(db)
	if err != nil {
		return err
	}

	fmt.Println(strings.Repeat("-", 60))

	err, appliedNow := applyMigrations(db, applied, files)
	if err != nil {
		return err
	}

	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("Migrations applied this run: %d\n", appliedNow)
	fmt.Println(strings.Repeat("-", 60))

	return nil
}

func getFiles(path *string) (error, []string) {
	var files []string
	err := filepath.WalkDir(*path, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".sql") {
			files = append(files, path)
		}
		return nil
	})
	return err, files
}

func getAppliedMigrations(db *sql.DB) (error, map[string]bool) {

	rows, err := db.Query("SELECT filename FROM migrations")
	if err != nil {
		return fmt.Errorf("failed to query migrations: %w", err), nil
	}
	defer rows.Close()

	err, applied := verifyExecutedMigration(rows)
	if err != nil {
		return err, nil
	}

	return nil, applied
}

func verifyExecutedMigration(rows *sql.Rows) (error, map[string]bool) {
	applied := map[string]bool{}
	for rows.Next() {
		var fname string
		if err := rows.Scan(&fname); err != nil {
			return err, applied
		}
		applied[fname] = true
	}

	return nil, applied
}

func applyMigrations(db *sql.DB, applied map[string]bool, files []string) (error, int) {
	var appliedNow int
	for _, file := range files {
		base := filepath.Base(file)
		if applied[base] {
			fmt.Printf("%v %s (already applied)\n", utils.ApplyColor(utils.Grey, "[SKIP]"), base)
			continue
		}

		fmt.Printf("%v %s\n", utils.ApplyColor(utils.Yellow, "Migrating:"), base)
		start := time.Now()
		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", base, err), 0
		}
		_, err = db.Exec(string(content))
		if err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", base, err), 0
		}
		_, err = db.Exec("INSERT INTO migrations (filename) VALUES (?)", base)
		if err != nil {
			return fmt.Errorf("failed to record migration %s: %w", base, err), 0
		}
		elapsed := time.Since(start).Seconds()
		fmt.Printf("%v %s (%.2f seconds)\n", utils.ApplyColor(utils.Green, "Migrated:"), base, elapsed)
		appliedNow++
	}

	return nil, appliedNow
}
