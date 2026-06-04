package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	lang "jsongen/internal/lang"
)

// Config holds all CLI configuration
type Config struct {
	Input  string
	Lang   string
	Output string
	Pretty bool
}

// ConfigDir returns the directory for jsongen config
func ConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".jsongen"), nil
}

// SaveDefaultLanguage saves the default language to config
func SaveDefaultLanguage(lang string) error {
	dir, err := ConfigDir()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, "default-lang"), []byte(lang), 0644)
}

// LoadDefaultLanguage loads the default language from config
func LoadDefaultLanguage() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(filepath.Join(dir, "default-lang"))
	if err != nil {
		return "", err
	}

	return string(data), nil
}

// NormalizeLanguage converts aliases to canonical flags and returns the normalized lang + valid flag
func NormalizeLanguage(langStr string) (string, bool) {
	_, ok := lang.SupportedLangs[strings.ToLower(langStr)]
	return strings.ToLower(langStr), ok
}

// Validate checks the configuration is valid
func (c *Config) Validate() error {
	if c.Lang == "" {
		return fmt.Errorf("language must be specified")
	}

	_, ok := lang.SupportedLangs[strings.ToLower(c.Lang)]
	if !ok {
		return fmt.Errorf("unsupported language: %s", c.Lang)
	}

	return nil
}
