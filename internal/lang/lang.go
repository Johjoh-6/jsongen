package lang

import (
	"fmt"
	goland "jsongen/internal/lang/go"
	python "jsongen/internal/lang/py"
	"jsongen/internal/lang/rs"
	"jsongen/internal/lang/swift"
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

// TODO: Add where new language support
var SupportedLangs = map[string]string{"go": "Go", "ts": "TypeScript", "py": "Python", "rs": "Rust", "swift": "Swift"}

// GetSupportedLanguages returns all supported languages
func GetSupportedLanguages() []Language {
	langs := make([]Language, len(SupportedLangs))
	for flag, name := range SupportedLangs {
		langs = append(langs, Language{Flag: flag, Name: name})
	}
	return langs
}

// GetSupportedLanguageFlags returns just the flags
func GetSupportedLanguageFlags() []string {
	flags := make([]string, len(SupportedLangs))
	i := 0
	for flag := range SupportedLangs {
		flags[i] = flag
		i++
	}
	return flags
}

// IsSupported checks if a language flag is supported
func IsSupported(flag string) bool {
	_, ok := SupportedLangs[strings.ToLower(flag)]
	return ok
}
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
	case "swift":
		return &swift.SwiftGenerator{}, nil
	default:
		return nil, fmt.Errorf("unsupported language: %s", langFlag)
	}
}
