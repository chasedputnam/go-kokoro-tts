package text

import (
	"regexp"
	"strings"
)

// Chunker is responsible for splitting text into manageable pieces that fit within the model's token limits.
type Chunker struct {
	maxLength int
	// Simple regex for sentence boundaries (. ! ?) followed by whitespace or end of string
	sentenceBoundary *regexp.Regexp
}

// NewChunker creates a new Chunker with the specified maximum chunk length.
// maxLength is an approximate character length target for splitting.
func NewChunker(maxLength int) *Chunker {
	return &Chunker{
		maxLength:        maxLength,
		sentenceBoundary: regexp.MustCompile(`([.!?])(?:\s+|$)`),
	}
}

// Chunk splits the input text into a slice of strings, attempting to break at sentence boundaries.
func (c *Chunker) Chunk(text string) []string {
	if text == "" {
		return nil
	}

	text = strings.TrimSpace(text)
	if len(text) <= c.maxLength {
		return []string{text}
	}

	var chunks []string
	
	// Split by sentence boundaries but keep the punctuation.
	// We'll replace the boundary with a special marker to split on.
	marker := "\x00"
	markedText := c.sentenceBoundary.ReplaceAllString(text, "$1"+marker)
	sentences := strings.Split(markedText, marker)

	var currentChunk strings.Builder
	for _, sentence := range sentences {
		sentence = strings.TrimSpace(sentence)
		if sentence == "" {
			continue
		}

		// If a single sentence is longer than maxLength, we split it strictly by maxLength chunks.
		if currentChunk.Len()+len(sentence)+1 > c.maxLength {
			if currentChunk.Len() > 0 {
				chunks = append(chunks, currentChunk.String())
				currentChunk.Reset()
			}

			// Hard chunk on rune boundaries to avoid splitting multi-byte UTF-8 characters
			// (e.g. IPA symbols) which would produce invalid sequences for espeak-ng.
			runes := []rune(sentence)
			for len(runes) > c.maxLength {
				chunks = append(chunks, string(runes[:c.maxLength]))
				runes = runes[c.maxLength:]
			}
			if len(runes) > 0 {
				currentChunk.WriteString(string(runes))
			}
		} else {
			if currentChunk.Len() > 0 {
				currentChunk.WriteString(" ")
			}
			currentChunk.WriteString(sentence)
		}
	}

	if currentChunk.Len() > 0 {
		chunks = append(chunks, currentChunk.String())
	}

	return chunks
}
