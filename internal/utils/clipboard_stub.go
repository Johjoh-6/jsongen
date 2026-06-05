//go:build noclipboard

package utils

import (
	"fmt"
)

// ReadClipboard is a stub for environments without clipboard
func ReadClipboard() ([]byte, error) {
	return nil, fmt.Errorf("clipboard not available in this environment")
}
