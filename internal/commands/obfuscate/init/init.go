package init

import (
	"fmt"
	"os/exec"
)

const (
	obfuscatorPackage = "javascript-obfuscator"
)

var installObfuscatorFunc = installJavascriptObfuscator

// Install javascript-obfuscator
func installJavascriptObfuscator() error {
	cmd := exec.Command("npm", "install", "-g", obfuscatorPackage)
	cmd.Stdout = nil
	cmd.Stderr = nil
	fmt.Println("Installing javascript-obfuscator...")
	return cmd.Run()
}

// Init obfuscator installing the javascript-obfuscator
func Init() error {
	err := installObfuscatorFunc()
	if err != nil {
		return fmt.Errorf("Failed to install javascript-obfuscator: %v", err)
	}
	return nil
}
