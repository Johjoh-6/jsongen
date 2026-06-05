package parser

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseJSON_SimpleObject(t *testing.T) {
	json := []byte(`{"name": "John", "age": 30}`)
	result, err := ParseJSON(json)

	assert.NoError(t, err)
	assert.Len(t, result.Structs, 1)
	assert.Equal(t, "Root", result.Structs[0].Name)
	assert.Len(t, result.Structs[0].Fields, 2)
}

func TestParseJSON_NestedObject(t *testing.T) {
	json := []byte(`{
		"user": {
			"name": "John",
			"address": {
				"city": "NYC",
				"street": "Main St"
			}
		}
	}`)
	result, err := ParseJSON(json)

	assert.NoError(t, err)
	assert.Len(t, result.Structs, 2) // Root and Address
}

func TestParseJSON_Array(t *testing.T) {
	json := []byte(`{"tags": ["admin", "user"]}`)
	result, err := ParseJSON(json)

	assert.NoError(t, err)
	assert.Len(t, result.Structs, 1)
	assert.True(t, result.Structs[0].Fields[0].IsArray)
}

func TestParseValue_PrimitiveTypes(t *testing.T) {
	result := &ParsedResult{Structs: make([]Struct, 0)}

	// Test string
	typ, isArray := parseValue("hello", "test", result)
	assert.Equal(t, "string", typ)
	assert.False(t, isArray)

	// Test int
	typ, isArray = parseValue(float64(42), "test", result)
	assert.Equal(t, "int", typ)
	assert.False(t, isArray)

	// Test array
	typ, isArray = parseValue([]any{"a", "b"}, "test", result)
	assert.Equal(t, "string", typ)
	assert.True(t, isArray)
}
