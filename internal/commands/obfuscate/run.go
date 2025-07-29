package obfuscate

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	obfuscatorPackage = "javascript-obfuscator"
)

var obfuscateJSFunc = obfuscateJS
var installObfuscatorFunc = installJavascriptObfuscator

// Run obfuscates files in the given path according to the provided options.
func Run() error {
	fsFlag := flag.NewFlagSet("obfuscate:run", flag.ExitOnError)
	path := fsFlag.String("path", "", "Path to directory or file to obfuscate")
	fsFlag.StringVar(path, "p", "", "Shorthand for --path")
	dest := fsFlag.String("dest", "", "Destination directory for obfuscated files")
	fsFlag.StringVar(dest, "d", "", "Shorthand for --dest")

	// Strings Transformations
	stringArray := fsFlag.Bool("string-array", true, "Enable string array transformation")
	stringArrayRotate := fsFlag.Bool("string-array-rotate", true, "Enable string array rotate")
	stringArrayShuffle := fsFlag.Bool("string-array-shuffle", true, "Enable string array shuffle")
	stringArrayThreshold := fsFlag.Float64("string-array-threshold", 0.75, "String array threshold (0-1)")
	stringArrayIndexShift := fsFlag.Bool("string-array-index-shift", true, "Enable string array index shift")
	stringArrayIndexesType := fsFlag.String("string-array-indexes-type", "hexadecimal-number", "String array indexes type (hexadecimal-number|hexadecimal-numeric-string)")
	stringArrayWrappersCount := fsFlag.Int("string-array-wrappers-count", 1, "String array wrappers count")
	stringArrayWrappersType := fsFlag.String("string-array-wrappers-type", "variable", "String array wrappers type (variable|function)")
	stringArrayWrappersChainedCalls := fsFlag.Bool("string-array-wrappers-chained-calls", true, "Enable string array wrappers chained calls")
	stringArrayEncoding := fsFlag.String("string-array-encoding", "none", "String array encoding (none|base64|rc4)")

	// Identifiers Transformations
	identifierNamesGenerator := fsFlag.String("identifier-names-generator", "hexadecimal", "Identifier names generator (hexadecimal|mangled|dictionary)")
	identifiersPrefix := fsFlag.String("identifiers-prefix", "", "Prefix for identifiers")
	renameGlobals := fsFlag.Bool("rename-globals", false, "Rename global identifiers")
	renameProperties := fsFlag.Bool("rename-properties", false, "Rename properties")

	// Other Transformations
	compact := fsFlag.Bool("compact", true, "Enable compact output")
	simplify := fsFlag.Bool("simplify", true, "Enable code simplification")
	transformObjectKeys := fsFlag.Bool("transform-object-keys", false, "Transform object keys")
	numbersToExpressions := fsFlag.Bool("numbers-to-expressions", false, "Convert numbers to expressions")
	controlFlowFlattening := fsFlag.Bool("control-flow-flattening", false, "Enable control flow flattening")
	controlFlowFlatteningThreshold := fsFlag.Float64("control-flow-flattening-threshold", 0.75, "Control flow flattening threshold (0-1)")
	deadCodeInjection := fsFlag.Bool("dead-code-injection", false, "Enable dead code injection")
	deadCodeInjectionThreshold := fsFlag.Float64("dead-code-injection-threshold", 0.4, "Dead code injection threshold (0-1)")

	// Parse flags
	err := fsFlag.Parse(os.Args[2:])
	if err != nil {
		return err
	}

	if *path == "" || *dest == "" {
		return fmt.Errorf("you must provide both --path and --dest")
	}

	var files []string
	err = filepath.WalkDir(*path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && (strings.HasSuffix(d.Name(), ".js") || strings.HasSuffix(d.Name(), ".jsx")) {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to walk directory: %w", err)
	}

	if len(files) == 0 {
		fmt.Printf("No .js or .jsx files found in path: %s\n", *path)
		return nil
	}

	fmt.Printf("Found %d file(s) to obfuscate.\n", len(files))

	for _, file := range files {
		rel, err := filepath.Rel(*path, file)
		if err != nil {
			return fmt.Errorf("failed to get relative path: %w", err)
		}
		destFile := filepath.Join(*dest, rel)
		if err := os.MkdirAll(filepath.Dir(destFile), 0755); err != nil {
			return fmt.Errorf("failed to create destination directory: %w", err)
		}
		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", file, err)
		}

		obfuscated := obfuscateJSFunc(string(content), map[string]interface{}{
			"stringArray":                     *stringArray,
			"stringArrayRotate":               *stringArrayRotate,
			"stringArrayShuffle":              *stringArrayShuffle,
			"stringArrayThreshold":            *stringArrayThreshold,
			"stringArrayIndexShift":           *stringArrayIndexShift,
			"stringArrayIndexesType":          *stringArrayIndexesType,
			"stringArrayWrappersCount":        *stringArrayWrappersCount,
			"stringArrayWrappersType":         *stringArrayWrappersType,
			"stringArrayWrappersChainedCalls": *stringArrayWrappersChainedCalls,
			"stringArrayEncoding":             *stringArrayEncoding,
			"identifierNamesGenerator":        *identifierNamesGenerator,
			"identifiersPrefix":               *identifiersPrefix,
			"renameGlobals":                   *renameGlobals,
			"renameProperties":                *renameProperties,
			"compact":                         *compact,
			"simplify":                        *simplify,
			"transformObjectKeys":             *transformObjectKeys,
			"numbersToExpressions":            *numbersToExpressions,
			"controlFlowFlattening":           *controlFlowFlattening,
			"controlFlowFlatteningThreshold":  *controlFlowFlatteningThreshold,
			"deadCodeInjection":               *deadCodeInjection,
			"deadCodeInjectionThreshold":      *deadCodeInjectionThreshold,
		})
		if err := os.WriteFile(destFile, []byte(obfuscated), 0644); err != nil {
			return fmt.Errorf("failed to write obfuscated file %s: %w", destFile, err)
		}
		fmt.Printf("Obfuscated: %s -> %s\n", file, destFile)
	}
	fmt.Println("Obfuscation complete.")
	return nil
}

// obfuscateJS integrates with javascript-obfuscator via Node.js
func obfuscateJS(input string, options map[string]interface{}) string {
	tmpIn, err := os.CreateTemp("", "obf-in-*.js")
	if err != nil {
		return input // fallback
	}
	defer os.Remove(tmpIn.Name())
	tmpIn.WriteString(input)
	tmpIn.Close()

	tmpOut, err := os.CreateTemp("", "obf-out-*.js")
	if err != nil {
		return input
	}
	tmpOut.Close()
	defer os.Remove(tmpOut.Name())

	args := []string{tmpIn.Name(), "--output", tmpOut.Name()}

	if b, ok := options["stringArray"].(bool); ok && !b {
		args = append(args, "--string-array", "false")
	}
	if b, ok := options["stringArrayRotate"].(bool); ok && !b {
		args = append(args, "--rotate-string-array", "false")
	}
	if b, ok := options["stringArrayShuffle"].(bool); ok && !b {
		args = append(args, "--shuffle-string-array", "false")
	}
	if v, ok := options["stringArrayThreshold"].(float64); ok {
		args = append(args, "--string-array-threshold", fmt.Sprintf("%f", v))
	}
	if b, ok := options["stringArrayIndexShift"].(bool); ok && !b {
		args = append(args, "--string-array-index-shift", "false")
	}
	if v, ok := options["stringArrayIndexesType"].(string); ok {
		args = append(args, "--string-array-indexes-type", v)
	}
	if v, ok := options["stringArrayWrappersCount"].(int); ok {
		args = append(args, "--string-array-wrappers-count", fmt.Sprintf("%d", v))
	}
	if v, ok := options["stringArrayWrappersType"].(string); ok {
		args = append(args, "--string-array-wrappers-type", v)
	}
	if b, ok := options["stringArrayWrappersChainedCalls"].(bool); ok && !b {
		args = append(args, "--string-array-wrappers-chained-calls", "false")
	}
	if v, ok := options["stringArrayEncoding"].(string); ok && v != "none" {
		args = append(args, "--string-array-encoding", v)
	}
	if v, ok := options["identifierNamesGenerator"].(string); ok {
		args = append(args, "--identifier-names-generator", v)
	}
	if v, ok := options["identifiersPrefix"].(string); ok && v != "" {
		args = append(args, "--identifiers-prefix", v)
	}
	if b, ok := options["renameGlobals"].(bool); ok && b {
		args = append(args, "--rename-globals", "true")
	}
	if b, ok := options["renameProperties"].(bool); ok && b {
		args = append(args, "--rename-properties", "true")
	}
	if b, ok := options["compact"].(bool); ok && !b {
		args = append(args, "--compact", "false")
	}
	if b, ok := options["simplify"].(bool); ok && !b {
		args = append(args, "--simplify", "false")
	}
	if b, ok := options["transformObjectKeys"].(bool); ok && b {
		args = append(args, "--transform-object-keys", "true")
	}
	if b, ok := options["numbersToExpressions"].(bool); ok && b {
		args = append(args, "--numbers-to-expressions", "true")
	}
	if b, ok := options["controlFlowFlattening"].(bool); ok && b {
		args = append(args, "--control-flow-flattening", "true")
	}
	if v, ok := options["controlFlowFlatteningThreshold"].(float64); ok {
		args = append(args, "--control-flow-flattening-threshold", fmt.Sprintf("%f", v))
	}
	if b, ok := options["deadCodeInjection"].(bool); ok && b {
		args = append(args, "--dead-code-injection", "true")
	}
	if v, ok := options["deadCodeInjectionThreshold"].(float64); ok {
		args = append(args, "--dead-code-injection-threshold", fmt.Sprintf("%f", v))
	}

	cmd := exec.Command("javascript-obfuscator", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Println("Obfuscator error:", string(out))
		return input // fallback
	}
	obf, err := os.ReadFile(tmpOut.Name())
	if err != nil {
		return input
	}
	return string(obf)
}

// Install javascript-obfuscator
func installJavascriptObfuscator() error {
	cmd := exec.Command("npm", "install", "-g", obfuscatorPackage)
	cmd.Stdout = nil
	cmd.Stderr = nil
	fmt.Println("Installing javascript-obfuscator globally via npm...")
	return cmd.Run()
}

// Init obfuscator installing the javascript-obfuscator
func InitObfuscator() error {
	err := installObfuscatorFunc()
	if err != nil {
		return fmt.Errorf("Failed to install javascript-obfuscator: %v", err)
	}
	return nil
}
