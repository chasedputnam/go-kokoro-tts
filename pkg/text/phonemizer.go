package text

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

var langCodeRe = regexp.MustCompile(`^[a-zA-Z]{2,3}(-[a-zA-Z0-9]{2,4})?$`)

// ESpeakPhonemizer implements the Phonemizer interface using the local espeak-ng binary.
type ESpeakPhonemizer struct {
	executablePath string
}

// NewESpeakPhonemizer creates a new ESpeakPhonemizer.
// It validates that espeak-ng is available in PATH at construction time.
func NewESpeakPhonemizer() *ESpeakPhonemizer {
	path, err := exec.LookPath("espeak-ng")
	if err != nil {
		// Fall back to bare name; the error will surface on first Phonemize call.
		path = "espeak-ng"
	}
	return &ESpeakPhonemizer{
		executablePath: path,
	}
}

// Phonemize converts the given text into IPA phonemes using espeak-ng.
// langCode should be a valid espeak-ng language code (e.g., "en-us").
func (p *ESpeakPhonemizer) Phonemize(text string, langCode string) (string, error) {
	if text == "" {
		return "", nil
	}

	if langCode == "" {
		langCode = "en-us" // default
	} else if !langCodeRe.MatchString(langCode) {
		return "", fmt.Errorf("invalid language code format: %q", langCode)
	}

	// Example command: espeak-ng -q -v en-us --ipa "hello world"
	cmd := exec.Command(p.executablePath, "-q", "-v", langCode, "--ipa", text)

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("espeak-ng execution failed: %w, stderr: %s", err, stderr.String())
	}

	// Trim trailing newlines and whitespace added by espeak-ng.
	phonemes := strings.TrimSpace(out.String())

	// espeak-ng emits a newline between sentence groups (one per input sentence).
	// Replace internal newlines with a space so the token stream is continuous
	// and the model doesn't see a spurious pad token mid-sequence, which causes
	// an audible glottal-stop artifact (heard as a muffled "ek" or clang at the
	// point where the newline token appears).
	phonemes = strings.ReplaceAll(phonemes, "\n", " ")
	phonemes = strings.Join(strings.Fields(phonemes), " ")

	// espeak-ng sometimes outputs an underscore "_" to indicate a pause or tie,
	// depending on the exact version and flags. We can keep it raw here and let
	// the Tokenizer handle mapping.
	return phonemes, nil
}
