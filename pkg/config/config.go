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

const DefaultConfigDir = ".jsongen"
const DefaultLangFile = "default-lang"

// ConfigDir returns the directory for jsongen config
func ConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, DefaultConfigDir), nil
}

// SaveDefaultLanguage saves the default language to config
func SaveDefaultLanguage(lang string) error {
	dir, err := ConfigDir()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0750); err != nil {
		return err
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()

	file, err := root.Create(DefaultLangFile)
	if err != nil {
		return err
	}
	defer file.Close()

	if _, err := file.WriteString(lang); err != nil {
		return err
	}

	return file.Chmod(0600)
}

// LoadDefaultLanguage loads the default language from config
func LoadDefaultLanguage() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()

	data, err := root.ReadFile(DefaultLangFile)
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
