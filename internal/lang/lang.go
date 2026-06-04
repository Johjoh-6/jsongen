package lang

import (
	"fmt"
	goland "jsongen/internal/lang/go"
	python "jsongen/internal/lang/py"
	"jsongen/internal/lang/rs"
	"jsongen/internal/lang/ts"
	"strings"
)

// Language represents a supported language
type Language struct {
	Flag string
	Name string
}

// Generator interface for all language generators
type Generator interface {
	Generate(jsonData []byte, pretty bool) (string, error)
}

// GetSupportedLanguages returns all supported languages
func GetSupportedLanguages() []Language {
	return []Language{
		{Flag: "go", Name: "Go"},
		{Flag: "ts", Name: "TypeScript"},
		{Flag: "py", Name: "Python"},
		{Flag: "rs", Name: "Rust"},
	}
}

// GetSupportedLanguageFlags returns just the flags
func GetSupportedLanguageFlags() []string {
	langs := GetSupportedLanguages()
	flags := make([]string, len(langs))
	for i, lang := range langs {
		flags[i] = lang.Flag
	}
	return flags
}

// IsSupported checks if a language flag is supported
func IsSupported(flag string) bool {
	for _, lang := range GetSupportedLanguages() {
		if lang.Flag == flag {
			return true
		}
	}
	return false
}

// GetGenerator returns the generator for the specified language
func GetGenerator(langFlag string) (Generator, error) {
	switch strings.ToLower(langFlag) {
	case "go":
		return &goland.GoGenerator{}, nil
	case "ts":
		return &ts.TypeScriptGenerator{}, nil
	case "py":
		return &python.PythonGenerator{}, nil
	case "rs":
		return &rs.RustGenerator{}, nil
	default:
		return nil, fmt.Errorf("unsupported language: %s", langFlag)
	}
}
