package migrate

import (
	"flag"
	"fmt"
	"io/ioutil"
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
		fmt.Println("You must provide a path to migration files with --path or -p")
		fs.Usage()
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

	var files []string
	err = filepath.WalkDir(*path, func(path string, d os.DirEntry, err error) error {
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
		fmt.Printf("No .sql migration files found in path: %s\n", *path)
		fmt.Println(strings.Repeat("-", 60))
		return nil
	}

	fmt.Printf("Found %d migration file(s) in '%s'.\n", len(files), *path)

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

	fmt.Println(strings.Repeat("-", 60))

	var appliedNow int
	for _, file := range files {
		base := filepath.Base(file)
		if applied[base] {
			fmt.Printf("\033[90m[SKIP]\033[0m %s (already applied)\n", base)
			continue
		}

		fmt.Printf("\033[33mMigrating:\033[0m %s\n", base)
		start := time.Now()
		content, err := ioutil.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", base, err)
		}
		_, err = db.Exec(string(content))
		if err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", base, err)
		}
		_, err = db.Exec("INSERT INTO migrations (filename) VALUES (?)", base)
		if err != nil {
			return fmt.Errorf("failed to record migration %s: %w", base, err)
		}
		elapsed := time.Since(start).Seconds()
		fmt.Printf("\033[32mMigrated:\033[0m %s (%.2f seconds)\n", base, elapsed)
		appliedNow++
	}
	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("Migrations applied this run: %d\n", appliedNow)
	fmt.Println(strings.Repeat("-", 60))

	return nil
}
