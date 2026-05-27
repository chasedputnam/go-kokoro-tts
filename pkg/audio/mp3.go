package audio

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
)

// WriteMP3 writes the audio samples to a WAV file temporarily,
// then uses ffmpeg to encode it to MP3 at the specified output path.
func WriteMP3(filename string, samples []float32, sampleRate int) error {
	// First, write to a temporary WAV file
	tempWav, err := os.CreateTemp("", "kokoro-audio-*.wav")
	if err != nil {
		return fmt.Errorf("failed to create temp wav file: %w", err)
	}
	tempWavPath := tempWav.Name()
	tempWav.Close()
	defer os.Remove(tempWavPath)

	err = WriteWAV(tempWavPath, samples, sampleRate)
	if err != nil {
		return fmt.Errorf("failed to write intermediate wav: %w", err)
	}

	// Use ffmpeg to convert to mp3
	cmd := exec.Command("ffmpeg", "-y", "-i", tempWavPath, "-acodec", "libmp3lame", "-q:a", "2", filename)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err = cmd.Run()
	if err != nil {
		return fmt.Errorf("ffmpeg mp3 encoding failed: %w, stderr: %s", err, stderr.String())
	}

	return nil
}
