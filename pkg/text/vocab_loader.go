package text

import (
	"encoding/json"
	"fmt"
	"os"
)

// LoadVocabulary loads a JSON file mapping character strings to integer IDs.
func LoadVocabulary(filepath string) (map[rune]int64, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read vocabulary file: %w", err)
	}

	var strVocab map[string]int64
	if err := json.Unmarshal(data, &strVocab); err != nil {
		return nil, fmt.Errorf("failed to parse vocabulary JSON: %w", err)
	}

	runeVocab := make(map[rune]int64, len(strVocab))
	for k, v := range strVocab {
		runes := []rune(k)
		if len(runes) == 1 {
			runeVocab[runes[0]] = v
		} else {
			// Some vocabularies might have multi-character keys (e.g., special tokens).
			// Depending on the exact tokenizer logic for Kokoro, we might need to handle them differently.
			// Assuming single characters for standard phonemes for now.
			// We can map the first character or ignore. Let's map it if length is 1.
			// Actually, Kokoro Python uses a simple dictionary.
			// We will just map single runes for simplicity, or we could change Tokenizer to use strings.
			// Given our Tokenizer processes `[]rune`, we expect single runes.
			if len(runes) > 0 {
				// For special tokens like `<pad>`, we might need to rethink.
				// But let's stick to single runes if it matches our tokenizer implementation.
				// Wait, the Python Kokoro uses simple characters for phonemes.
			}
		}
	}

	// For any multi-character tokens, our Tokenizer (which loops over runes) won't match them directly unless modified.
	// But let's ensure single runes work perfectly.
	for k, v := range strVocab {
		runes := []rune(k)
		if len(runes) == 1 {
			runeVocab[runes[0]] = v
		}
	}

	return runeVocab, nil
}
