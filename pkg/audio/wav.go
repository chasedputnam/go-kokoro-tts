package audio

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strings"
)

// WriteWAV writes a slice of float32 audio samples (typically in range [-1.0, 1.0])
// to a WAV file at the specified sample rate.
func WriteWAV(filename string, samples []float32, sampleRate int) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create wav file: %w", err)
	}
	defer file.Close()

	numSamples := uint32(len(samples))
	numChannels := uint16(1)
	bitsPerSample := uint16(16)
	byteRate := uint32(sampleRate) * uint32(numChannels) * uint32(bitsPerSample/8)
	blockAlign := numChannels * (bitsPerSample / 8)
	dataSize := numSamples * uint32(bitsPerSample/8)
	chunkSize := 36 + dataSize

	// Write RIFF header
	if err := binary.Write(file, binary.BigEndian, []byte("RIFF")); err != nil {
		return err
	}
	if err := binary.Write(file, binary.LittleEndian, chunkSize); err != nil {
		return err
	}
	if err := binary.Write(file, binary.BigEndian, []byte("WAVE")); err != nil {
		return err
	}

	// Write fmt chunk
	if err := binary.Write(file, binary.BigEndian, []byte("fmt ")); err != nil {
		return err
	}
	if err := binary.Write(file, binary.LittleEndian, uint32(16)); err != nil {
		return err
	}
	if err := binary.Write(file, binary.LittleEndian, uint16(1)); err != nil { // PCM format
		return err
	}
	if err := binary.Write(file, binary.LittleEndian, numChannels); err != nil {
		return err
	}
	if err := binary.Write(file, binary.LittleEndian, uint32(sampleRate)); err != nil {
		return err
	}
	if err := binary.Write(file, binary.LittleEndian, byteRate); err != nil {
		return err
	}
	if err := binary.Write(file, binary.LittleEndian, blockAlign); err != nil {
		return err
	}
	if err := binary.Write(file, binary.LittleEndian, bitsPerSample); err != nil {
		return err
	}

	// Write data chunk
	if err := binary.Write(file, binary.BigEndian, []byte("data")); err != nil {
		return err
	}
	if err := binary.Write(file, binary.LittleEndian, dataSize); err != nil {
		return err
	}

	// Convert float32 to int16 PCM and write
	for _, sample := range samples {
		// Clip sample to [-1.0, 1.0]
		if sample > 1.0 {
			sample = 1.0
		} else if sample < -1.0 {
			sample = -1.0
		}
		
		// Scale to int16 range
		intSample := int16(sample * math.MaxInt16)
		if err := binary.Write(file, binary.LittleEndian, intSample); err != nil {
			return err
		}
	}

	return nil
}

// ReadWAVSamples reads a WAV or MP3 audio file and returns the samples as float32.
// WAV files are read directly; MP3 files are decoded via ffmpeg.
func ReadWAVSamples(filename string) ([]float32, error) {
	if strings.HasSuffix(strings.ToLower(filename), ".mp3") {
		return readMP3Samples(filename)
	}
	return readWAVSamples(filename)
}

// readWAVSamples reads a 16-bit PCM WAV file and returns samples as float32 in [-1.0, 1.0].
func readWAVSamples(filename string) ([]float32, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open wav file %q: %w", filename, err)
	}
	defer file.Close()

	// Skip the 44-byte standard WAV header.
	// We trust our own WriteWAV format: RIFF/WAVE, fmt chunk (16 bytes), data chunk.
	if _, err := file.Seek(44, 0); err != nil {
		return nil, fmt.Errorf("failed to seek past wav header in %q: %w", filename, err)
	}

	var samples []float32
	for {
		var s int16
		if err := binary.Read(file, binary.LittleEndian, &s); err != nil {
			break // EOF
		}
		samples = append(samples, float32(s)/math.MaxInt16)
	}
	return samples, nil
}

// readMP3Samples decodes an MP3 file to raw PCM via ffmpeg and returns float32 samples.
func readMP3Samples(filename string) ([]float32, error) {
	// Decode to signed 16-bit little-endian PCM on stdout.
	cmd := exec.Command("ffmpeg", "-i", filename, "-f", "s16le", "-acodec", "pcm_s16le", "-")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffmpeg decode failed for %q: %w, stderr: %s", filename, err, stderr.String())
	}

	raw := stdout.Bytes()
	if len(raw)%2 != 0 {
		return nil, fmt.Errorf("unexpected odd byte count decoding %q", filename)
	}
	samples := make([]float32, len(raw)/2)
	for i := range samples {
		s := int16(binary.LittleEndian.Uint16(raw[i*2:]))
		samples[i] = float32(s) / math.MaxInt16
	}
	return samples, nil
}
