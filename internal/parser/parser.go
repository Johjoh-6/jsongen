package parser

import (
	"encoding/json"
	"fmt"
	"jsongen/internal/utils"
)

type Field struct {
	Name    string
	Type    string
	IsArray bool
}

type Struct struct {
	Name   string
	Fields []Field
}

type ParsedResult struct {
	Structs  []Struct
	RootType string
}

func ParseJSON(jsonData []byte) (*ParsedResult, error) {
	var root any
	if err := json.Unmarshal(jsonData, &root); err != nil {
		return nil, fmt.Errorf("malformed JSON: %w", err)
	}

	result := &ParsedResult{
		Structs: make([]Struct, 0),
	}

	switch data := root.(type) {
	case map[string]any:
		parseObject(data, "Root", result)
		result.RootType = "Root"
	case []any:
		if len(data) > 0 {
			// For root-level arrays, wrap the first element in a struct named "Root"
			parseObject(map[string]any{"element": data[0]}, "Root", result)
			result.RootType = "[]Root"
		}
	default:
		return nil, fmt.Errorf("unsupported JSON root type: %T", root)
	}

	// Reverse to ensure Root comes first (parent before children)
	for i, j := 0, len(result.Structs)-1; i < j; i, j = i+1, j-1 {
		result.Structs[i], result.Structs[j] = result.Structs[j], result.Structs[i]
	}

	return result, nil
}

func parseObject(obj map[string]any, typeName string, result *ParsedResult) {
	if typeAlreadyExists(typeName, result) {
		return
	}

	s := Struct{
		Name:   typeName,
		Fields: make([]Field, 0),
	}

	for fieldName, value := range obj {
		fieldType, isArray := parseValue(value, fieldName, result)
		s.Fields = append(s.Fields, Field{
			Name:    fieldName, // Preserve original name for JSON tags
			Type:    fieldType,
			IsArray: isArray,
		})
	}

	result.Structs = append(result.Structs, s)
}

func parseValue(value any, name string, result *ParsedResult) (string, bool) {
	switch v := value.(type) {
	case nil:
		return "Any", false
	case bool:
		return "bool", false
	case float64:
		if v == float64(int64(v)) {
			return "int", false
		}
		return "float64", false
	case string:
		return "string", false
	case map[string]any:
		nestedName := utils.Capitalize(name) // Capitalize for Go type names
		parseObject(v, nestedName, result)
		return nestedName, false
	case []any:
		if len(v) == 0 {
			return "Any", true
		}
		// For nested arrays, append "Element" to the field name
		elemType, _ := parseValue(v[0], name+"Element", result)
		return elemType, true
	default:
		return "Any", false
	}
}

func typeAlreadyExists(name string, result *ParsedResult) bool {
	for _, s := range result.Structs {
		if s.Name == name {
			return true
		}
	}
	return false
}
