package text

import (
	"fmt"
)

// Tokenizer maps characters (runes) to integer token IDs based on a vocabulary.
type Tokenizer struct {
	vocab map[rune]int64
}

// DefaultKokoroVocab returns the hardcoded default vocabulary used by the original Python implementation.
func DefaultKokoroVocab() map[rune]int64 {
	pad := "$"
	punctuation := ";:,.!?¡¿—…\"«»“” "
	letters := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	lettersIpa := "ɑɐɒæɓʙβɔɕçɗɖðʤəɘɚɛɜɝɞɟʄɡɠɢʛɦɧħɥʜɨɪʝɭɬɫɮʟɱɯɰŋɳɲɴøɵɸθœɶʘɹɺɾɻʀʁɽʂʃʈʧʉʊʋⱱʌɣɤʍχʎʏʑʐʒʔʡʕʢǀǁǂǃˈˌːˑʼʴʰʱʲʷˠˤ˞↓↑→↗↘'̩'ᵻ"
	
	symbols := []rune(pad + punctuation + letters + lettersIpa)
	
	vocab := make(map[rune]int64)
	for i, r := range symbols {
		vocab[r] = int64(i)
	}
	return vocab
}

// NewTokenizer creates a new Tokenizer with the provided vocabulary.
// If vocab is nil or empty, it defaults to the Kokoro standard vocabulary.
func NewTokenizer(vocab map[rune]int64) *Tokenizer {
	if vocab == nil || len(vocab) == 0 {
		vocab = DefaultKokoroVocab()
	}
	return &Tokenizer{
		vocab: vocab,
	}
}

// Tokenize converts a sequence of phonemes into a slice of integer token IDs.
// Unknown characters are mapped to 0 (or a designated UNK token, assuming 0 here).
func (t *Tokenizer) Tokenize(phonemes string) ([]int64, error) {
	var tokens []int64
	
	for _, r := range phonemes {
		if id, ok := t.vocab[r]; ok {
			tokens = append(tokens, id)
		}
		// Unknown runes are skipped — they are not in the Kokoro vocab.
		// Mapping them to 0 (the pad/boundary token) would corrupt inference
		// by injecting spurious utterance-boundary signals mid-sequence.
	}
	
	if len(tokens) == 0 {
		return nil, fmt.Errorf("tokenizer produced empty token list for input: %q", phonemes)
	}
	
	return tokens, nil
}
