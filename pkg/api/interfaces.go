package api

// TextNormalizer handles abbreviations, numbers, and basic punctuation stripping.
type TextNormalizer interface {
	Normalize(text string) (string, error)
}

// Phonemizer converts normalized text into phonemes (e.g., IPA).
type Phonemizer interface {
	Phonemize(text string, langCode string) (string, error)
}

// VoiceProfile represents the loaded voice style vector.
type VoiceProfile []float32

// VoiceLoader loads voice style vectors from disk.
type VoiceLoader interface {
	Load(name string) (VoiceProfile, error)
}
