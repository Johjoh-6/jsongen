package parser

import (
	"log"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseJSONSimpleObject(t *testing.T) {
	json := []byte(`{"name": "John", "age": 30}`)
	result, err := ParseJSON(json)

	assert.NoError(t, err)
	assert.Len(t, result.Structs, 1)
	assert.Equal(t, "Root", result.RootType)
	assert.Len(t, result.Structs[0].Fields, 2)
}

func TestParseJSONNestedObject(t *testing.T) {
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
	assert.Len(t, result.Structs, 3) // ✅ Expects 3 structs (Root, User, Address)
	assert.Equal(t, "Root", result.RootType)
	assert.Len(t, result.Structs[0].Fields, 1)
	assert.Equal(t, "User", result.Structs[1].Name)
	assert.Len(t, result.Structs[1].Fields, 2)
	assert.Equal(t, "Address", result.Structs[2].Name)
	assert.Len(t, result.Structs[2].Fields, 2)

}

func TestParseJSONNestedObject2(t *testing.T) {
	json := []byte(`{
    "name": "France",
    "capital": "Paris",
    "population": 67364357,
    "dimensions": {
      "height": 4800,
      "width": 8000,
      "area": 551695
    },
    "currency": "Euro",
    "languages": [
      "French"
    ],
    "region": "Europe",
    "subregion": "Western Europe",
    "flag": "https://upload.wikimedia.org/wikipedia/commons/c/c3/Flag_of_France.svg"
  }`)
	result, err := ParseJSON(json)

	log.Printf("Result %+v", result.Structs)
	assert.NoError(t, err)
	assert.Len(t, result.Structs, 2) // ✅ Expects 2 structs (Root, dimensions)
	assert.Equal(t, "Root", result.RootType)
	assert.Len(t, result.Structs[0].Fields, 9)
	assert.Equal(t, "Dimensions", result.Structs[1].Name)
	assert.Len(t, result.Structs[1].Fields, 3)

}

func TestParseJSONArray(t *testing.T) {
	json := []byte(`{"tags": ["admin", "user"]}`)
	result, err := ParseJSON(json)

	assert.NoError(t, err)
	assert.Len(t, result.Structs, 1)
	assert.True(t, result.Structs[0].Fields[0].IsArray)
}

func TestParseValuePrimitiveTypes(t *testing.T) {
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
