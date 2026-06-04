package python

import (
	"encoding/json"
	"fmt"
	"jsongen/internal/utils"
	"strings"
)

// PythonGenerator implements the Generator interface for Python
type PythonGenerator struct{}

// Generate creates Python dataclasses from JSON
func (g *PythonGenerator) Generate(jsonData []byte, pretty bool) (string, error) {
	var data map[string]any
	if err := json.Unmarshal(jsonData, &data); err != nil {
		return "", err
	}

	var sb strings.Builder
	sb.WriteString("from dataclasses import dataclass\n")
	sb.WriteString("from typing import Optional, List, Dict, Any\n\n")

	for name, fields := range data {
		if fieldMap, ok := fields.(map[string]any); ok {
			sb.WriteString(fmt.Sprintf("@dataclass\n"))
			sb.WriteString(fmt.Sprintf("class %s:\n", utils.Capitalize(name)))
			for fieldName, fieldType := range fieldMap {
				pyType := inferPythonType(fieldType)
				sb.WriteString(fmt.Sprintf("    %s: %s\n",
					fieldName, pyType))
			}
			sb.WriteString("\n")
		}
	}

	return sb.String(), nil
}

func inferPythonType(v any) string {
	switch v.(type) {
	case float64:
		return "float"
	case int, int32, int64:
		return "int"
	case string:
		return "str"
	case bool:
		return "bool"
	case []any:
		return "List[Any]"
	case map[string]any:
		return "Dict[str, Any]"
	default:
		return "Any"
	}
}
