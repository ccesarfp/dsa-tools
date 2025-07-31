package help

import (
	"fmt"

	"ccesarfp.com/dsa-tools/internal/config"
)

// Help prints the available obfuscate commands and flags.
func Help() error {
	fmt.Println("Available obfuscate commands:")
	fmt.Println("  obfuscate help     Show obfuscate help")
	fmt.Println("  obfuscate init     Install javascript-obfuscator")
	fmt.Println("  obfuscate run      Obfuscate JavaScript files using javascript-obfuscator")
	fmt.Println("\nFlags:")
	fmt.Println("  --path, -p                         Path to directory or file to obfuscate (required)")
	fmt.Println("  --dest, -d                         Destination directory for obfuscated files (required)")

	fmt.Println("\nString Array Transformations:")
	fmt.Println("  --string-array                     Enable string array transformation (default: true)")
	fmt.Println("  --string-array-rotate             Enable string array rotate (default: true)")
	fmt.Println("  --string-array-shuffle            Enable string array shuffle (default: true)")
	fmt.Println("  --string-array-threshold          String array threshold (0-1) (default: 0.75)")
	fmt.Println("  --string-array-index-shift        Enable string array index shift (default: true)")
	fmt.Println("  --string-array-indexes-type       String array indexes type (hexadecimal-number|hexadecimal-numeric-string) (default: hexadecimal-number)")
	fmt.Println("  --string-array-wrappers-count     String array wrappers count (default: 1)")
	fmt.Println("  --string-array-wrappers-type      String array wrappers type (variable|function) (default: variable)")
	fmt.Println("  --string-array-wrappers-chained-calls  Enable wrappers chained calls (default: true)")
	fmt.Println("  --string-array-encoding           String array encoding (none|base64|rc4) (default: none)")

	fmt.Println("\nIdentifiers Transformations:")
	fmt.Println("  --identifier-names-generator      Identifier names generator (hexadecimal|mangled|dictionary) (default: hexadecimal)")
	fmt.Println("  --identifiers-prefix              Prefix for identifiers (default: \"\")")
	fmt.Println("  --rename-globals                  Rename global identifiers (default: false)")
	fmt.Println("  --rename-properties               Rename properties (default: false)")

	fmt.Println("\nOther Transformations:")
	fmt.Println("  --compact                         Enable compact output (default: true)")
	fmt.Println("  --simplify                        Enable code simplification (default: true)")
	fmt.Println("  --transform-object-keys           Transform object keys (default: false)")
	fmt.Println("  --numbers-to-expressions          Convert numbers to expressions (default: false)")
	fmt.Println("  --control-flow-flattening         Enable control flow flattening (default: false)")
	fmt.Println("  --control-flow-flattening-threshold  Control flow flattening threshold (0-1) (default: 0.75)")
	fmt.Println("  --dead-code-injection             Enable dead code injection (default: false)")
	fmt.Println("  --dead-code-injection-threshold   Dead code injection threshold (0-1) (default: 0.4)")

	fmt.Println("\nExample:")
	fmt.Printf("  %s obfuscate:run --path ./src --dest ./dist --string-array-encoding base64\n", config.AppName)
	return nil
}
