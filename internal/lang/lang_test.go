package lang

import (
	"slices"
	"testing"
)

func TestGetSupportedLanguages(t *testing.T) {
	langs := GetSupportedLanguages()
	t.Logf("Found %d supported languages", len(langs))

	for _, l := range langs {
		if l.Flag == "" || l.Name == "" {
			t.Errorf("Language has empty Flag or Name: %+v", l)
		}
	}
}

func TestGetSupportedLanguageFlags(t *testing.T) {
	flags := GetSupportedLanguageFlags()
	expectedFlags := []string{"go", "ts", "py", "rs", "swift"}

	if len(flags) != len(expectedFlags) {
		t.Errorf("Expected %d flags, got %d", len(expectedFlags), len(flags))
		return
	}

	for _, expectedFlag := range expectedFlags {
		if !slices.Contains(flags, expectedFlag) {
			t.Errorf("Flag %q not found in supported languages", expectedFlag)
		}
	}
}

func TestIsSupported(t *testing.T) {
	tests := []struct {
		flag     string
		shouldBe bool
		name     string
	}{
		{"go", true, "Go"},
		{"ts", true, "TypeScript"},
		{"py", true, "Python"},
		{"rs", true, "Rust"},
		{"swift", true, "Swift"},
		{"GO", true, "case insensitive"},
		{"TS", true, "case insensitive"},
		{"GoLang", false, "mixed case"},
		{"unknown", false, "unsupported"},
		{"", false, "empty string"},
	}

	for _, tt := range tests {
		result := IsSupported(tt.flag)
		if result != tt.shouldBe {
			t.Errorf("%s: expected %v for flag '%s', got %v", tt.name, tt.shouldBe, tt.flag, result)
		}
	}
}

func TestGetGenerator(t *testing.T) {
	tests := []struct {
		flag      string
		expectErr bool
		name      string
	}{
		{"go", false, "Go generator"},
		{"ts", false, "TypeScript generator"},
		{"py", false, "Python generator"},
		{"rs", false, "Rust generator"},
		{"swift", false, "Swift generator"},
		{"unknown", true, "unsupported language"},
	}

	for _, tt := range tests {
		generator, err := GetGenerator(tt.flag)
		if tt.expectErr {
			if err == nil {
				t.Errorf("%s: expected error but got none", tt.name)
			} else {
				t.Logf("%s: correctly returned error for unsupported language %q", tt.name, tt.flag)
			}
		} else {
			if err != nil {
				t.Errorf("%s: unexpected error %v", tt.name, err)
			}
			if generator == nil {
				t.Errorf("%s: expected non-nil generator, got nil", tt.name)
			}
		}
	}
}
