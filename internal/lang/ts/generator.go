package ts

import (
	"encoding/json"
	"fmt"
	"jsongen/internal/utils"
	"strings"
)

// TypeScriptGenerator implements the Generator interface for TypeScript
type TypeScriptGenerator struct{}

// Generate creates TypeScript types from JSON
func (g *TypeScriptGenerator) Generate(jsonData []byte, pretty bool) (string, error) {
	var data map[string]any
	if err := json.Unmarshal(jsonData, &data); err != nil {
		return "", err
	}

	var sb strings.Builder

	for name, fields := range data {
		if fieldMap, ok := fields.(map[string]any); ok {
			sb.WriteString(fmt.Sprintf("export interface %s {\n", utils.Capitalize(name)))
			for fieldName, fieldType := range fieldMap {
				tsType := inferTypeScriptType(fieldType)
				sb.WriteString(fmt.Sprintf("  %s: %s;\n", fieldName, tsType))
			}
			sb.WriteString("}\n\n")
		}
	}

	return sb.String(), nil
}

func inferTypeScriptType(v any) string {
	switch v.(type) {
	case float64:
		return "number"
	case int, int32, int64:
		return "number"
	case string:
		return "string"
	case bool:
		return "boolean"
	case []any:
		return "any[]"
	case map[string]any:
		return "Record<string, any>"
	default:
		return "any"
	}
}
