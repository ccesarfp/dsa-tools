package migrate

import "fmt"

// Help prints the available migration commands.
func Help() error {
	fmt.Println("Available migrate commands:")
	fmt.Println("  migrate help     Show migration help")
	fmt.Println("  migrate init     Create migrations table")
	fmt.Println("  migrate run      Run migration files (use --path or -p)")
	fmt.Println("  migrate fake-run Store migration files in database (use --path or -p)")
	fmt.Println("  migrate status   Show migration file status (use --path or -p)")
	return nil
}
