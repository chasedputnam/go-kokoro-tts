package audio

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/ebitengine/oto/v3"
)

var (
	otoCtx     *oto.Context
	otoReady   chan struct{}
	ctxOnce    sync.Once
	ctxInitErr error
)

// StreamWAV plays a slice of float32 audio samples through the system's default audio device.
func StreamWAV(samples []float32, sampleRate int) error {
	ctxOnce.Do(func() {
		// Oto supports 1 context per application. We initialize it on first use.
		options := &oto.NewContextOptions{
			SampleRate:   sampleRate,
			ChannelCount: 1, // Kokoro TTS generates mono audio
			Format:       oto.FormatSignedInt16LE,
		}
		otoCtx, otoReady, ctxInitErr = oto.NewContext(options)
	})

	if ctxInitErr != nil {
		return fmt.Errorf("failed to initialize audio context: %w", ctxInitErr)
	}

	<-otoReady

	// Convert float32 to int16 PCM (little-endian)
	var pcmBuf bytes.Buffer
	for _, sample := range samples {
		if sample > 1.0 {
			sample = 1.0
		} else if sample < -1.0 {
			sample = -1.0
		}
		intSample := int16(sample * math.MaxInt16)
		// Ignore error as bytes.Buffer.Write doesn't error
		binary.Write(&pcmBuf, binary.LittleEndian, intSample)
	}

	// Create a player and play
	player := otoCtx.NewPlayer(&pcmBuf)
	player.Play()

	for player.IsPlaying() {
		time.Sleep(10 * time.Millisecond)
	}

	// It's safe to close the player after it's done
	return player.Close()
}
