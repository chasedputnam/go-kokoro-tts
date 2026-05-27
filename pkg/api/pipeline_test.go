package api

import (
	"sync"
	"testing"
)

// Mock components for testing
type mockNormalizer struct{}
func (m *mockNormalizer) Normalize(text string) (string, error) { return text, nil }

type mockPhonemizer struct{}
func (m *mockPhonemizer) Phonemize(text string, langCode string) (string, error) { return "həloʊ", nil }

type mockTokenizer struct{}
func (m *mockTokenizer) Tokenize(phonemes string) ([]int64, error) { return []int64{1, 2, 3}, nil }

type mockInferenceEngine struct{}
func (m *mockInferenceEngine) Synthesize(tokens []int64, style VoiceProfile, speed float32) ([]float32, error) {
	return []float32{0.1, 0.2, 0.3}, nil
}

func TestPipeline_Synthesize(t *testing.T) {
	pipeline := NewPipeline(
		&mockNormalizer{},
		&mockPhonemizer{},
		&mockTokenizer{},
		&mockInferenceEngine{},
	)

	voice := VoiceProfile{1.0, 2.0}

	audio, err := pipeline.Synthesize("hello", "en-us", voice, 1.0)
	if err != nil {
		t.Fatalf("Synthesize failed: %v", err)
	}

	if len(audio) != 3 {
		t.Errorf("Expected 3 audio samples, got %d", len(audio))
	}
}

func TestPipeline_Concurrency(t *testing.T) {
	pipeline := NewPipeline(
		&mockNormalizer{},
		&mockPhonemizer{},
		&mockTokenizer{},
		&mockInferenceEngine{},
	)

	voice := VoiceProfile{1.0, 2.0}
	
	const numGoroutines = 100
	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(idx int) {
			defer wg.Done()
			audio, err := pipeline.Synthesize("hello", "en-us", voice, 1.0)
			if err != nil {
				t.Errorf("Goroutine %d failed: %v", idx, err)
				return
			}
			if len(audio) != 3 {
				t.Errorf("Goroutine %d: Expected 3 audio samples, got %d", idx, len(audio))
			}
		}(i)
	}

	wg.Wait()
}
