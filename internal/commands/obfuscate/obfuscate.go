package obfuscate

import (
	"fmt"
)

// Help prints the available obfuscate commands.
func Help() error {
	fmt.Println("Available obfuscate commands:")
	fmt.Println("  obfuscate:run      Obfuscate files (use --path or -p, --dest or -d)")
	return nil
}

// Re-export Run from run.go
