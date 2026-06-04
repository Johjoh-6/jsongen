package utils

import (
	"fmt"
	"os"

	"golang.design/x/clipboard"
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

// ReadClipboard reads from system clipboard
func ReadClipboard() ([]byte, error) {
	err := clipboard.Init()
	if err != nil {
		return nil, err
	}
	data := clipboard.Read(clipboard.FmtText)
	if data == nil {
		return nil, fmt.Errorf("clipboard is empty")
	}
	return data, nil
}
