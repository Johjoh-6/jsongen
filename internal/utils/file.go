package utils

import (
	"fmt"
	"os"
)

// ReadInput reads JSON from file or clipboard
func ReadInput(path string) ([]byte, error) {
	if path == "" {
		return ReadClipboard()
	}
	return os.ReadFile(path)
}

// WriteOutput writes code to file or stdout
func WriteOutput(path string, code string) error {
	if path == "" {
		fmt.Print(code)
		return nil
	}
	return os.WriteFile(path, []byte(code), 0644)
}
