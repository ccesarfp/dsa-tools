package migrate

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"ccesarfp.com/dsa-tools/internal/utils"
	_ "github.com/go-sql-driver/mysql"
)

// Status shows the status of the SQL migrations in the specified directory.
func Status() error {
	err := utils.LoadEnvFile(".env")
	if err != nil {
		fmt.Println("Warning: could not load .env file:", err)
	}

	fs := flag.NewFlagSet("migrate:status", flag.ExitOnError)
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

	// Walk recursively to find .sql files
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

	if len(files) == 0 {
		fmt.Printf("No .sql migration files found in path: %s\n", *path)
		return nil
	}

	applied := map[string]string{}
	rows, err := db.Query("SELECT filename, applied_at FROM migrations")
	if err != nil {
		return fmt.Errorf("failed to query migrations: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var fname, appliedAt string
		if err := rows.Scan(&fname, &appliedAt); err != nil {
			return err
		}
		applied[fname] = appliedAt
	}

	type migrationRow struct {
		Name      string
		Status    string
		AppliedAt string
	}
	var rowsData []migrationRow
	maxName, maxStatus, maxAppliedAt := len("Migration name"), len("Status"), len("Applied At")
	for _, file := range files {
		base := filepath.Base(file)
		if appliedAt, ok := applied[base]; ok {
			// Parse and format date to MM/DD/YYYY HH:MM:SS
			formattedAt := appliedAt
			if len(appliedAt) >= 19 {
				if t, err := time.Parse("2006-01-02T15:04:05Z", appliedAt[:20]); err == nil {
					formattedAt = t.Format("01/02/2006 15:04:05")
				}
			}
			row := migrationRow{base, utils.ApplyColor(utils.Green, "Ran"), formattedAt}
			rowsData = append(rowsData, row)
			if len(base) > maxName {
				maxName = len(base)
			}
			if len("Ran") > maxStatus {
				maxStatus = len("Ran")
			}
			if len(formattedAt) > maxAppliedAt {
				maxAppliedAt = len(formattedAt)
			}
		} else {
			row := migrationRow{base, utils.ApplyColor(utils.Yellow, "Pending"), "-"}
			rowsData = append(rowsData, row)
			if len(base) > maxName {
				maxName = len(base)
			}
			if len("Pending") > maxStatus {
				maxStatus = len("Pending")
			}
			if len("-") > maxAppliedAt {
				maxAppliedAt = len("-")
			}
		}
	}
	// Minimum width for Status and Applied At
	if maxStatus < 8 {
		maxStatus = 8
	}
	if maxAppliedAt < 19 {
		maxAppliedAt = 19
	}
	headerFmt := "| %-" + fmt.Sprintf("%d", maxName) + "s | %-" + fmt.Sprintf("%d", maxStatus) + "s | %-" + fmt.Sprintf("%d", maxAppliedAt) + "s |\n"
	sep := "+" + strings.Repeat("-", maxName+2) + "+" + strings.Repeat("-", maxStatus+2) + "+" + strings.Repeat("-", maxAppliedAt+2) + "+"
	fmt.Println(sep)
	fmt.Printf(headerFmt, "Migration name", "Status", "Applied At")
	fmt.Println(sep)
	for _, row := range rowsData {
		statusClean := stripANSI(row.Status)
		if len(statusClean) > maxStatus {
			maxStatus = len(statusClean) + 1
		}
		fmt.Printf(
			"| %-*s | %s%s | %-*s |\n",
			maxName, row.Name,
			row.Status, strings.Repeat(" ", maxStatus-len(statusClean)),
			maxAppliedAt, row.AppliedAt,
		)
	}
	fmt.Println(sep)

	return nil
}

// Regex to remove ANSI escape sequences
var ansiRegexp = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(s string) string {
	return ansiRegexp.ReplaceAllString(s, "")
}
