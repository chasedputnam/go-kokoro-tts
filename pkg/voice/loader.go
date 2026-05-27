package voice

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/chasedputnam/go-kokoro-tts/pkg/api"
)

// BinaryVoiceLoader loads voice style vectors from raw binary files containing float32 values.
type BinaryVoiceLoader struct {
	basePath string
}

// NewBinaryVoiceLoader creates a new BinaryVoiceLoader looking for files in basePath.
func NewBinaryVoiceLoader(basePath string) *BinaryVoiceLoader {
	return &BinaryVoiceLoader{
		basePath: basePath,
	}
}

// Load reads a binary file and parses it as a slice of float32s.
func (l *BinaryVoiceLoader) Load(name string) (api.VoiceProfile, error) {
	filePath := filepath.Join(l.basePath, name+".bin")
	
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open voice profile %q: %w", name, err)
	}
	defer file.Close()

	// Read all data into memory
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read voice profile %q: %w", name, err)
	}

	// Check for NumPy magic header: \x93NUMPY
	magic := []byte{0x93, 'N', 'U', 'M', 'P', 'Y'}
	dataOffset := 0
	if bytes.HasPrefix(data, magic) {
		if len(data) < 10 {
			return nil, fmt.Errorf("invalid npy file: too short")
		}
		majorVersion := data[6]
		var headerLen int
		if majorVersion == 1 {
			headerLen = int(binary.LittleEndian.Uint16(data[8:10]))
			dataOffset = 10 + headerLen
		} else if majorVersion == 2 {
			headerLen = int(binary.LittleEndian.Uint32(data[8:12]))
			dataOffset = 12 + headerLen
		} else {
			return nil, fmt.Errorf("unsupported npy version: %d", majorVersion)
		}

		// Validate dtype: Kokoro voice profiles must be little-endian float32 ('<f4').
		// A different dtype (e.g. float64 or big-endian) would cause binary.Read to
		// produce garbage values without any error.
		headerBytes := data[10 : 10+headerLen]
		if !strings.Contains(string(headerBytes), "'<f4'") && !strings.Contains(string(headerBytes), "\"<f4\"") {
			return nil, fmt.Errorf("unsupported npy dtype in voice profile %q: expected '<f4' (little-endian float32)", name)
		}
	}

	if dataOffset >= len(data) {
		return nil, fmt.Errorf("invalid npy file: header longer than file size")
	}

	rawData := data[dataOffset:]
	if len(rawData)%4 != 0 {
		return nil, fmt.Errorf("invalid file size %d for voice profile %q, raw data must be multiple of 4", len(rawData), name)
	}

	numFloats := len(rawData) / 4
	profile := make(api.VoiceProfile, numFloats)

	buf := bytes.NewReader(rawData)
	err = binary.Read(buf, binary.LittleEndian, &profile)
	if err != nil && err != io.EOF {
		return nil, fmt.Errorf("failed to parse binary data for voice profile %q: %w", name, err)
	}

	return profile, nil
}

// BlendVoices mathematically blends multiple voice profiles using the specified weights.
// If weights don't sum to 100, they are normalized.
func BlendVoices(profiles []api.VoiceProfile, weights []float32) (api.VoiceProfile, error) {
	if len(profiles) == 0 {
		return nil, fmt.Errorf("no profiles provided for blending")
	}
	if len(profiles) != len(weights) {
		return nil, fmt.Errorf("number of profiles (%d) does not match number of weights (%d)", len(profiles), len(weights))
	}

	profileLen := len(profiles[0])
	for _, p := range profiles {
		if len(p) != profileLen {
			return nil, fmt.Errorf("profile length mismatch: expected %d, got %d", profileLen, len(p))
		}
	}

	// Normalize weights
	var totalWeight float32
	for _, w := range weights {
		totalWeight += w
	}
	if totalWeight <= 0 {
		return nil, fmt.Errorf("total weight must be greater than 0")
	}

	normalizedWeights := make([]float32, len(weights))
	for i, w := range weights {
		normalizedWeights[i] = w / totalWeight
	}

	blended := make(api.VoiceProfile, profileLen)
	for i := 0; i < profileLen; i++ {
		var val float32
		for j, p := range profiles {
			val += p[i] * normalizedWeights[j]
		}
		blended[i] = val
	}

	return blended, nil
}
