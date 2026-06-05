//go:build !noclipboard

package utils

import (
	"fmt"

	"golang.design/x/clipboard"
)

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
