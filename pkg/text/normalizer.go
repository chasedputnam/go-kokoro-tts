package text

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/divan/num2words"
)

// BasicEnglishNormalizer provides a simple rule-based normalization for English text.
type BasicEnglishNormalizer struct {
	abbreviations map[string]string
	whitespaceRe  *regexp.Regexp
	numberRe      *regexp.Regexp
}

// NewBasicEnglishNormalizer creates a new BasicEnglishNormalizer.
func NewBasicEnglishNormalizer() *BasicEnglishNormalizer {
	return &BasicEnglishNormalizer{
		abbreviations: map[string]string{
			"mr.":    "mister",
			"mrs.":   "missus",
			"ms.":    "miss",
			"dr.":    "doctor",
			"prof.":  "professor",
			"st.":    "street", // Context-dependent in reality, simplified here
			"ave.":   "avenue",
			"blvd.":  "boulevard",
			"etc.":   "et cetera",
			"e.g.":   "for example",
			"i.e.":   "that is",
			"vs.":    "versus",
		},
		whitespaceRe: regexp.MustCompile(`\s+`),
		numberRe:     regexp.MustCompile(`\b\d+\b`),
	}
}

// Normalize applies basic abbreviation expansion, number expansion, and whitespace collapsing.
func (n *BasicEnglishNormalizer) Normalize(text string) (string, error) {
	// Simple whitespace collapsing
	text = strings.TrimSpace(text)
	text = n.whitespaceRe.ReplaceAllString(text, " ")

	// Expand numbers
	text = n.numberRe.ReplaceAllStringFunc(text, func(match string) string {
		num, err := strconv.Atoi(match)
		if err != nil {
			return match
		}
		// Convert number to words (e.g., 123 -> "one hundred twenty-three")
		// The num2words package uses " twenty three", we can leave it as is.
		word := num2words.Convert(num)
		return word
	})

	// Split by space to handle whole word abbreviations
	words := strings.Split(text, " ")
	for i, word := range words {
		lowerWord := strings.ToLower(word)
		// Check for direct match
		if expanded, ok := n.abbreviations[lowerWord]; ok {
			// Match case of first letter roughly
			if len(word) > 0 && word[0] >= 'A' && word[0] <= 'Z' && len(expanded) > 0 {
				expanded = strings.ToUpper(expanded[:1]) + expanded[1:]
			}
			words[i] = expanded
			continue
		}
		
		// Check for match without punctuation at the end, but keep the punctuation
		if len(lowerWord) > 0 {
			lastChar := lowerWord[len(lowerWord)-1]
			if lastChar == ',' || lastChar == ':' || lastChar == ';' || lastChar == '?' || lastChar == '!' {
				baseWord := lowerWord[:len(lowerWord)-1]
				if expanded, ok := n.abbreviations[baseWord]; ok {
					// Match case roughly
					if len(word) > 0 && word[0] >= 'A' && word[0] <= 'Z' && len(expanded) > 0 {
						expanded = strings.ToUpper(expanded[:1]) + expanded[1:]
					}
					words[i] = expanded + string(lastChar)
				}
			}
		}
	}

	return strings.Join(words, " "), nil
}
