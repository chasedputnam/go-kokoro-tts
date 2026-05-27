package text

import (
	"os/exec"
	"testing"
)

func TestESpeakPhonemizer_Phonemize(t *testing.T) {
	// Check if espeak-ng is installed
	_, err := exec.LookPath("espeak-ng")
	if err != nil {
		t.Skip("espeak-ng not found in PATH, skipping test")
	}

	phonemizer := NewESpeakPhonemizer()

	tests := []struct {
		name     string
		input    string
		langCode string
		expected string // Expected output might vary slightly depending on espeak-ng version
	}{
		{
			name:     "Simple word",
			input:    "hello",
			langCode: "en-us",
			// A rough check, exact IPA might be "həlˈoʊ" or similar
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := phonemizer.Phonemize(tt.input, tt.langCode)
			if err != nil {
				t.Errorf("ESpeakPhonemizer.Phonemize() error = %v, wantErr nil", err)
				return
			}
			if len(got) == 0 {
				t.Errorf("ESpeakPhonemizer.Phonemize() returned empty string")
			}
			t.Logf("Output: %s", got)
		})
	}
}
