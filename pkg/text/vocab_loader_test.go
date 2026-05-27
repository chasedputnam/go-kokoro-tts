package text

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadVocabulary(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "vocab_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	validJSON := `{"h": 1, "e": 2, "l": 3, "o": 4}`
	validPath := filepath.Join(tempDir, "valid.json")
	os.WriteFile(validPath, []byte(validJSON), 0644)

	invalidJSON := `{"h": 1, "e": 2,` // malformed
	invalidPath := filepath.Join(tempDir, "invalid.json")
	os.WriteFile(invalidPath, []byte(invalidJSON), 0644)

	tests := []struct {
		name     string
		filepath string
		expected map[rune]int64
		wantErr  bool
	}{
		{
			name:     "Valid vocabulary",
			filepath: validPath,
			expected: map[rune]int64{'h': 1, 'e': 2, 'l': 3, 'o': 4},
			wantErr:  false,
		},
		{
			name:     "Missing file",
			filepath: filepath.Join(tempDir, "missing.json"),
			expected: nil,
			wantErr:  true,
		},
		{
			name:     "Invalid JSON",
			filepath: invalidPath,
			expected: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := LoadVocabulary(tt.filepath)
			if (err != nil) != tt.wantErr {
				t.Errorf("LoadVocabulary() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("LoadVocabulary() = %v, want %v", got, tt.expected)
			}
		})
	}
}
