package utils

import (
	"testing"
)

func TestCapitalize(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello world", "Hello World"},
		{"HELLO WORLD", "Hello World"},
		{"hello", "Hello"},
		{"   hello world  ", "   Hello World  "},
		{"", ""},
		{"a b c d e f g h i j k l m n o p q r s t u v w x y z", "A B C D E F G H I J K L M N O P Q R S T U V W X Y Z"},
	}

	for _, tt := range tests {
		result := Capitalize(tt.input)
		if result != tt.expected {
			t.Errorf("Capitalize(%q) = %q; expected %q", tt.input, result, tt.expected)
		}
	}
}

func TestToUpper(t *testing.T) {
	tests := []struct {
		input    rune
		expected rune
	}{
		{'a', 'A'},
		{'Z', 'Z'},
		{'0', '0'},
		{'a', 'A'},
		{'x', 'X'},
	}

	for _, tt := range tests {
		result := ToUpper(tt.input)
		if result != tt.expected {
			t.Errorf("ToUpper(%v) = %v; expected %v", tt.input, result, tt.expected)
		}
	}
}

func TestToLower(t *testing.T) {
	tests := []struct {
		input    rune
		expected rune
	}{
		{'A', 'a'},
		{'Z', 'z'},
		{'0', '0'},
		{'a', 'a'},
		{'x', 'x'},
	}

	for _, tt := range tests {
		result := ToLower(tt.input)
		if result != tt.expected {
			t.Errorf("ToLower(%v) = %v; expected %v", tt.input, result, tt.expected)
		}
	}
}

func TestCamelCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello world", "helloWorld"},
		{"Hello_World", "helloWorld"},
		{"HELLO_WORLD_TEST", "helloWorldTest"},
		{"fooBar_baz", "fooBarBaz"},
		{"", ""},
		{"alreadyCamelCase", "alreadyCamelCase"},
		{"a_b_c_d", "aBCD"},
	}

	for _, tt := range tests {
		result := CamelCase(tt.input)
		if result != tt.expected {
			t.Errorf("CamelCase(%q) = %q; expected %q", tt.input, result, tt.expected)
		}
	}
}

func TestSnakeCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"helloWorld", "hello_world"},
		{"HelloWorld", "hello_world"},
		{"HELLOWORLD", "h_e_l_l_o_w_o_r_l_d"},
		{"fooBarBaz", "foo_bar_baz"},
		{"", ""},
		{"already_snake_case", "already_snake_case"},
		{"a_b_c_d", "a_b_c_d"},
	}

	for _, tt := range tests {
		result := SnakeCase(tt.input)
		if result != tt.expected {
			t.Errorf("SnakeCase(%q) = %q; expected %q", tt.input, result, tt.expected)
		}
	}
}

func TestPascalCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"helloWorld", "HelloWorld"},
		{"HelloWorld", "HelloWorld"},
		{"HELLOWORLD", "HELLOWORLD"},
		{"fooBarBaz", "FooBarBaz"},
		{"", ""},
		{"alreadyPascalCase", "AlreadyPascalCase"},
		{"a_b_c_d", "ABCD"},
	}

	for _, tt := range tests {
		result := PascalCase(tt.input)
		if result != tt.expected {
			t.Errorf("PascalCase(%q) = %q; expected %q", tt.input, result, tt.expected)
		}
	}
}
