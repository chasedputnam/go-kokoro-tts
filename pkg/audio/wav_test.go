package audio

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteWAV(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "wav_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	wavFile := filepath.Join(tempDir, "test.wav")
	samples := []float32{0.0, 0.5, -0.5, 1.0, -1.0, 1.5, -1.5} // Includes out of bounds
	sampleRate := 24000

	err = WriteWAV(wavFile, samples, sampleRate)
	if err != nil {
		t.Fatalf("WriteWAV failed: %v", err)
	}

	// Verify file exists and has correct size
	info, err := os.Stat(wavFile)
	if err != nil {
		t.Fatalf("failed to stat wav file: %v", err)
	}

	expectedSize := int64(44 + len(samples)*2) // 44 bytes header + 2 bytes per sample
	if info.Size() != expectedSize {
		t.Errorf("Expected file size %d, got %d", expectedSize, info.Size())
	}

	// Verify header contents loosely
	data, err := os.ReadFile(wavFile)
	if err != nil {
		t.Fatalf("failed to read wav file: %v", err)
	}

	if !bytes.HasPrefix(data, []byte("RIFF")) {
		t.Errorf("Missing RIFF header")
	}
	if !bytes.Contains(data, []byte("WAVE")) {
		t.Errorf("Missing WAVE header")
	}
	
	// Check the max clipped values
	// 1.5 should be clipped to 1.0 (32767)
	// -1.5 should be clipped to -1.0 (-32768)
	// Last sample is -1.5, which is -32768 or 0x00 0x80 in little endian
	lastSampleBytes := data[len(data)-2:]
	var lastSampleInt int16
	binary.Read(bytes.NewReader(lastSampleBytes), binary.LittleEndian, &lastSampleInt)
	if lastSampleInt != -32767 {
		t.Errorf("Expected clipped max negative value -32767, got %d", lastSampleInt)
	}
}
