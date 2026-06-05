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

func ToUpper(r rune) rune {
	return unicode.ToUpper(r)
}

func ToLower(r rune) rune {
	return unicode.ToLower(r)
}

func CamelCase(s string) string {
	// If no underscores or spaces, return as-is (already camelCase)
	if !strings.ContainsAny(s, "_ ") {
		return s
	}

	s = strings.ReplaceAll(s, " ", "_")
	parts := strings.Split(s, "_")

	if len(parts) == 0 {
		return s
	}

	// First part: lowercase only if it's all uppercase or PascalCase
	if isAllUppercase(parts[0]) || isPascalCase(parts[0]) {
		parts[0] = strings.ToLower(parts[0])
	}

	// Subsequent parts: capitalize first letter, lowercase rest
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
	// Convert to camelCase first, then capitalize first letter
	camel := CamelCase(s)
	if len(camel) == 0 {
		return camel
	}
	return strings.ToUpper(string(camel[0])) + camel[1:]
}

func isAllUppercase(s string) bool {
	for _, c := range s {
		if unicode.IsLower(c) {
			return false
		}
	}
	return len(s) > 0
}

func isPascalCase(s string) bool {
	if len(s) == 0 || !unicode.IsUpper([]rune(s)[0]) {
		return false
	}
	for _, c := range s[1:] {
		if unicode.IsUpper(c) {
			return false
		}
	}
	return true
}
