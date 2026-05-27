package text

import (
	"testing"
)

func TestBasicEnglishNormalizer_Normalize(t *testing.T) {
	normalizer := NewBasicEnglishNormalizer()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Basic whitespace collapsing",
			input:    "This   is  a    test.",
			expected: "This is a test.",
		},
		{
			name:     "Lowercase abbreviation",
			input:    "Please see dr. Smith.",
			expected: "Please see doctor Smith.",
		},
		{
			name:     "Capitalized abbreviation",
			input:    "Dr. Smith is here.",
			expected: "Doctor Smith is here.",
		},
		{
			name:     "Abbreviation with trailing punctuation",
			input:    "What about Mr., Mrs., and Ms.?",
			expected: "What about Mister, Missus, and Miss?",
		},
		{
			name:     "No abbreviations",
			input:    "Hello world!",
			expected: "Hello world!",
		},
		{
			name:     "Number expansion",
			input:    "I have 123 apples.",
			expected: "I have one hundred twenty-three apples.",
		},
		{
			name:     "Number expansion with zero",
			input:    "There are 0 ways.",
			expected: "There are zero ways.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizer.Normalize(tt.input)
			if err != nil {
				t.Errorf("BasicEnglishNormalizer.Normalize() error = %v, wantErr nil", err)
				return
			}
			if got != tt.expected {
				t.Errorf("BasicEnglishNormalizer.Normalize() = %v, want %v", got, tt.expected)
			}
		})
	}
}
