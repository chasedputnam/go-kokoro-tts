package api

import (
	"fmt"
	"strings"
)

// Tokenizer defines the interface for converting phonemes to token IDs.
type Tokenizer interface {
	Tokenize(phonemes string) ([]int64, error)
}

// InferenceEngine defines the interface for running the TTS model.
type InferenceEngine interface {
	Synthesize(tokens []int64, style VoiceProfile, speed float32) ([]float32, error)
}

// Pipeline orchestrates the end-to-end TTS generation process.
type Pipeline struct {
	normalizer TextNormalizer
	phonemizer Phonemizer
	tokenizer  Tokenizer
	model      InferenceEngine
}

// NewPipeline creates a new fully initialized TTS Pipeline.
func NewPipeline(normalizer TextNormalizer, phonemizer Phonemizer, tokenizer Tokenizer, model InferenceEngine) *Pipeline {
	return &Pipeline{
		normalizer: normalizer,
		phonemizer: phonemizer,
		tokenizer:  tokenizer,
		model:      model,
	}
}

// Synthesize takes raw text, a loaded voice profile, and speech speed,
// orchestrating normalization, phonemization, tokenization, and model inference.
func (p *Pipeline) Synthesize(text string, langCode string, voice VoiceProfile, speed float32) ([]float32, error) {
	// 1. Normalize
	normalized, err := p.normalizer.Normalize(text)
	if err != nil {
		return nil, fmt.Errorf("text normalization failed: %w", err)
	}

	if strings.TrimSpace(normalized) == "" {
		return nil, nil // Nothing to synthesize
	}

	// 2. Phonemize
	phonemes, err := p.phonemizer.Phonemize(normalized, langCode)
	if err != nil {
		return nil, fmt.Errorf("phonemization failed: %w", err)
	}

	// 3. Tokenize
	tokens, err := p.tokenizer.Tokenize(phonemes)
	if err != nil {
		return nil, fmt.Errorf("tokenization failed: %w", err)
	}

	// 4. Run Model
	audio, err := p.model.Synthesize(tokens, voice, speed)
	if err != nil {
		return nil, fmt.Errorf("model inference failed: %w", err)
	}

	return audio, nil
}
