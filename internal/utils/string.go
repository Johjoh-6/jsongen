package utils

import (
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func Capitalize(s string) string {
	return cases.Title(language.English).String(s)
}

// ToUpper converts a rune to uppercase
func ToUpper(r rune) rune {
	return unicode.ToUpper(r)
}

// ToLower converts a rune to lowercase
func ToLower(r rune) rune {
	return unicode.ToLower(r)
}

func CamelCase(s string) string {
	// Replace spaces with underscores for uniform handling
	s = strings.ReplaceAll(s, " ", "_")

	parts := strings.Split(s, "_")
	if len(parts) == 0 {
		return s
	}

	// First part: all lowercase
	parts[0] = strings.ToLower(parts[0])

	// Subsequent parts: capitalize first letter, rest lowercase
	for i := 1; i < len(parts); i++ {
		if len(parts[i]) > 0 {
			parts[i] = strings.ToUpper(string(parts[i][0])) + strings.ToLower(parts[i][1:])
		}
	}

	return strings.Join(parts, "")
}

func SnakeCase(s string) string {
	var result strings.Builder
	for i, c := range s {
		if unicode.IsUpper(c) && i > 0 {
			result.WriteRune('_')
		}
		result.WriteRune(unicode.ToLower(c))
	}
	return result.String()
}

func PascalCase(s string) string {
	if len(s) == 0 {
		return s
	}

	// Convert to camelCase first, then capitalize first letter
	camel := CamelCase(s)
	if len(camel) == 0 {
		return camel
	}
	return strings.ToUpper(string(camel[0])) + camel[1:]
}
