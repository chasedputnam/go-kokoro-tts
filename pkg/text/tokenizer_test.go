package text

import (
	"reflect"
	"testing"
)

func TestTokenizer_Tokenize(t *testing.T) {
	vocab := map[rune]int64{
		'h': 1,
		'ə': 2,
		'l': 3,
		'o': 4,
		'ʊ': 5,
	}
	tokenizer := NewTokenizer(vocab)

	tests := []struct {
		name     string
		input    string
		expected []int64
		wantErr  bool
	}{
		{
			name:     "Known tokens",
			input:    "həloʊ",
			expected: []int64{1, 2, 3, 4, 5},
			wantErr:  false,
		},
		{
			name:     "With unknown tokens",
			input:    "həxyzloʊ", // x, y, z are not in vocab and are skipped
			expected: []int64{1, 2, 3, 4, 5},
			wantErr:  false,
		},
		{
			name:     "Empty string",
			input:    "",
			expected: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tokenizer.Tokenize(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Tokenizer.Tokenize() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("Tokenizer.Tokenize() = %v, want %v", got, tt.expected)
			}
		})
	}
}
