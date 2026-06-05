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

	// Parse root based on type
	switch data := root.(type) {
	case map[string]any:
		for name, value := range data {
			if obj, ok := value.(map[string]any); ok {
				parseObject(obj, utils.Capitalize(name), result)
			} else if arr, ok := value.([]any); ok && len(arr) > 0 {
				parseObject(map[string]any{"element": arr[0]}, utils.Capitalize(name)+"Element", result)
			}
		}
		if len(data) == 1 {
			// If single key, use it as root type
			for name, value := range data {
				if _, ok := value.(map[string]any); ok {
					result.RootType = utils.Capitalize(name)
				}
			}
		}
	case []any:
		if len(data) > 0 {
			parseObject(map[string]any{"root": data[0]}, "Root", result)
			result.RootType = "[]Root"
		}
	default:
		return nil, fmt.Errorf("unsupported JSON root type: %T", root)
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
			Name:    fieldName,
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
		nestedName := utils.Capitalize(name)
		parseObject(v, nestedName, result)
		return nestedName, false

	case []any:
		if len(v) == 0 {
			return "Any", true
		}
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
