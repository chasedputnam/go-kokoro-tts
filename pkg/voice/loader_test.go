package voice

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/chasedputnam/go-kokoro-tts/pkg/api"
)

func TestBinaryVoiceLoader_Load(t *testing.T) {
	// Create a temporary directory for test voice profiles
	tempDir, err := os.MkdirTemp("", "voice_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	loader := NewBinaryVoiceLoader(tempDir)

	// Create a dummy valid voice profile
	validProfilePath := filepath.Join(tempDir, "valid_voice.bin")
	validData := []float32{1.0, -0.5, 3.14}
	f, err := os.Create(validProfilePath)
	if err != nil {
		t.Fatalf("failed to create valid voice file: %v", err)
	}
	err = binary.Write(f, binary.LittleEndian, validData)
	f.Close()
	if err != nil {
		t.Fatalf("failed to write valid voice data: %v", err)
	}

	// Create a dummy invalid voice profile (not a multiple of 4 bytes)
	invalidProfilePath := filepath.Join(tempDir, "invalid_voice.bin")
	f2, err := os.Create(invalidProfilePath)
	if err != nil {
		t.Fatalf("failed to create invalid voice file: %v", err)
	}
	f2.Write([]byte{0x01, 0x02}) // Only 2 bytes
	f2.Close()

	tests := []struct {
		name     string
		voice    string
		expected []float32
		wantErr  bool
	}{
		{
			name:     "Load valid voice",
			voice:    "valid_voice",
			expected: []float32{1.0, -0.5, 3.14},
			wantErr:  false,
		},
		{
			name:     "Load non-existent voice",
			voice:    "missing_voice",
			expected: nil,
			wantErr:  true,
		},
		{
			name:     "Load invalid size voice",
			voice:    "invalid_voice",
			expected: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := loader.Load(tt.voice)
			if (err != nil) != tt.wantErr {
				t.Errorf("BinaryVoiceLoader.Load() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && !reflect.DeepEqual([]float32(got), tt.expected) {
				t.Errorf("BinaryVoiceLoader.Load() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestBlendVoices(t *testing.T) {
	p1 := []float32{1.0, 1.0, 1.0}
	p2 := []float32{0.0, 0.0, 0.0}

	tests := []struct {
		name     string
		profiles []api.VoiceProfile
		weights  []float32
		expected api.VoiceProfile
		wantErr  bool
	}{
		{
			name:     "50/50 Blend",
			profiles: []api.VoiceProfile{p1, p2},
			weights:  []float32{50, 50},
			expected: []float32{0.5, 0.5, 0.5},
			wantErr:  false,
		},
		{
			name:     "60/40 Blend",
			profiles: []api.VoiceProfile{p1, p2},
			weights:  []float32{60, 40},
			expected: []float32{0.6, 0.6, 0.6},
			wantErr:  false,
		},
		{
			name:     "Mismatched slices",
			profiles: []api.VoiceProfile{p1},
			weights:  []float32{50, 50},
			expected: nil,
			wantErr:  true,
		},
		{
			name:     "Mismatched profile lengths",
			profiles: []api.VoiceProfile{p1, []float32{0.0, 0.0}},
			weights:  []float32{50, 50},
			expected: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := BlendVoices(tt.profiles, tt.weights)
			if (err != nil) != tt.wantErr {
				t.Errorf("BlendVoices() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				// Allow small floating point differences
				for i := range got {
					if got[i]-tt.expected[i] > 1e-6 || tt.expected[i]-got[i] > 1e-6 {
						t.Errorf("BlendVoices() = %v, want %v", got, tt.expected)
						break
					}
				}
			}
		})
	}
}
