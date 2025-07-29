package utils

import "os"

// fileExists checks if a given file path exists
func FileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
