package goland

import (
	"encoding/json"
	"fmt"
	"jsongen/internal/utils"
	"strings"
)

// GoGenerator implements the Generator interface for Go
type GoGenerator struct{}

// Generate creates Go structs from JSON
func (g *GoGenerator) Generate(jsonData []byte, pretty bool) (string, error) {
	var data map[string]any
	if err := json.Unmarshal(jsonData, &data); err != nil {
		return "", err
	}

	var sb strings.Builder
	sb.WriteString("package models\n\n")
	sb.WriteString("import \"encoding/json\"\n\n")

	for name, fields := range data {
		if fieldMap, ok := fields.(map[string]any); ok {
			sb.WriteString(fmt.Sprintf("type %s struct {\n", utils.Capitalize(name)))
			for fieldName, fieldType := range fieldMap {
				goType := inferGoType(fieldType)
				sb.WriteString(fmt.Sprintf("\t%s %s `json:\"%s\"`\n",
					utils.Capitalize(fieldName), goType, fieldName))
			}
			sb.WriteString("}\n\n")
		}
	}

	return sb.String(), nil
}

func inferGoType(v any) string {
	switch v.(type) {
	case float64:
		return "float64"
	case int, int32, int64:
		return "int"
	case string:
		return "string"
	case bool:
		return "bool"
	case []any:
		return "[]interface{}"
	case map[string]any:
		return "map[string]interface{}"
	default:
		return "interface{}"
	}
}
