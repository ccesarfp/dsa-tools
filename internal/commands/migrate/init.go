package migrate

import (
	"flag"
	"fmt"
	"os"

	"ccesarfp.com/dsa-tools/internal/utils"
	_ "github.com/go-sql-driver/mysql"
)

// Init initializes the migration control table in the database.
func Init() error {
	// Carrega .env
	err := utils.LoadEnvFile(".env")
	if err != nil {
		fmt.Println("Warning: could not load .env file:", err)
	}

	fs := flag.NewFlagSet("migrate:init", flag.ExitOnError)
	dsnFlag := fs.String("dsn", "", "MySQL DSN (overrides env vars)")
	fs.StringVar(dsnFlag, "d", "", "Shorthand for --dsn")

	err = fs.Parse(os.Args[2:])
	if err != nil {
		return err
	}

	dsn, err := utils.BuildMySQLDSN(*dsnFlag)
	if err != nil {
		return err
	}
	if *dsnFlag != "" {
		fmt.Println("Using DSN passed via flag")
	}

	db, err := utils.OpenMySQL(dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	err = utils.EnsureMigrationsTable(db, false)
	if err != nil {
		return err
	}

	fmt.Println("Migration table 'migrations' initialized successfully.")
	return nil
}
