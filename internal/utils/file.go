package utils

import (
	"fmt"
	"os"
	"path/filepath"
)

// ReadInput reads JSON from file or clipboard
func ReadInput(path string) ([]byte, error) {
	if path == "" {
		return ReadClipboard()
	}

	// clean the path
	cleanPath := filepath.Clean(path)
	dir := filepath.Dir(cleanPath)

	// use root to scope file access
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	return root.ReadFile(filepath.Base(cleanPath))
}

// WriteOutput writes code to file or stdout
func WriteOutput(path string, code string) error {
	if path == "" {
		fmt.Print(code)
		return nil
	}

	// clean the path
	cleanPath := filepath.Clean(path)
	dir := filepath.Dir(cleanPath)

	// create the directory if it doesn't exist
	if err := os.MkdirAll(dir, 0750); err != nil {
		return err
	}

	// use root to scope file access
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()

	file, err := root.Create(filepath.Base(cleanPath))
	if err != nil {
		return err
	}
	defer file.Close()

	if _, err = file.WriteString(code); err != nil {
		return err
	}
	return file.Chmod(0600)
}
