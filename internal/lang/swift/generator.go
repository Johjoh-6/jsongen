package swift

import (
	"encoding/json"
	"fmt"
	"jsongen/internal/utils"
	"strings"
)

// SwiftGenerator implements the Generator interface for Swift
type SwiftGenerator struct{}

// Generate creates Swift types from JSON
func (g *SwiftGenerator) Generate(jsonData []byte, pretty bool) (string, error) {
	var data map[string]any
	if err := json.Unmarshal(jsonData, &data); err != nil {
		return "", err
	}

	var sb strings.Builder
	sb.WriteString("import SwiftData\n")
	sb.WriteString("import Foundation\n\n")
	sb.WriteString("@Model\n")

	for name, fields := range data {
		if fieldMap, ok := fields.(map[string]any); ok {
			sb.WriteString(fmt.Sprintf("class %s {\n", utils.Capitalize(name)))
			for fieldName, fieldType := range fieldMap {
				swiftType := inferSwiftType(fieldType)
				sb.WriteString(fmt.Sprintf("  var %s: %s\n", fieldName, swiftType))
			}
			sb.WriteString("  init(\n")
			for fieldName := range fieldMap {
				sb.WriteString(fmt.Sprintf("    %s: %s,\n", fieldName, utils.Capitalize(fieldName)))
			}
			sb.WriteString("  ) {\n")
			for fieldName := range fieldMap {
				sb.WriteString(fmt.Sprintf("    self.%s = %s\n", fieldName, fieldName))
			}
			sb.WriteString("  }\n")
			sb.WriteString("}\n\n")
		}
	}

	return sb.String(), nil
}

func inferSwiftType(v any) string {
	switch v.(type) {
	case float64:
		return "Double"
	case int, int32, int64:
		return "Int"
	case string:
		return "String"
	case bool:
		return "Bool"
	case []any:
		return "[Any]"
	case map[string]any:
		return "[String: Any]"
	default:
		return "Any"
	}
}
