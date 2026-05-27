# go-kokoro-tts

A high-performance Golang Text-to-Speech (TTS) engine and CLI tool using the Kokoro-82M model. It leverages `onnxruntime_go` for fast Inference Engine execution and `espeak-ng` for Phonemizer text processing.

This project is in full feature parity with the original Python `kokoro-tts` implementation, providing robust document parsing, audio streaming, and voice blending in a natively compiled Go binary.

*For canonical definitions of the terminology used throughout this project, please refer to [CONTEXT.md](./CONTEXT.md).*

## Features

- **Native Go Pipeline**: Orchestrates Normalizer, Phonemizer, and Tokenizer components.
- **Advanced Text Normalization**: Automatically expands digits (e.g. `123` -> `one hundred twenty-three`) and common abbreviations.
- **Document Parsing**: Direct support for synthesizing `.epub`, `.pdf`, and `.txt` files, preserving structural Chapters.
- **Audio Streaming**: Real-time audio playback directly to system speakers using `oto`.
- **Flexible Output Formats**: Save Audio Samples as `WAV` or encode to `MP3` (requires `ffmpeg`).
- **Voice Blending**: Mathematically blend multiple Voice Profiles with custom percentage weights (e.g., `af_sarah:60,am_adam:40`).
- **Chunking & Merging**: Automatically segments long text inputs into manageable Chunks to stay within ONNX model token limits. Use `--split-output` to save each chunk separately, and `--merge-chunks` to concatenate them back into one file per chapter.
- **Standard Input (`stdin`)**: Allows reading text dynamically from shell pipes.
- **GPU Execution Support**: Optional hardware acceleration via CUDA or CoreML.
- **gRPC TTS Sidecar**: A standalone `tts-server` binary that exposes the synthesis pipeline over gRPC, allowing multiple applications to share a single ONNX engine instance.

## Prerequisites

- **Go 1.20+**
- **espeak-ng**: Must be installed and available in your system's `PATH`. Validated at startup.
  - Ubuntu/Debian: `sudo apt-get install espeak-ng`
  - macOS: `brew install espeak-ng`
- **ONNX Runtime**: You need the ONNX Runtime shared library (`.so`, `.dylib`, or `.dll`) installed on your system.
  - Download from the [official ONNX Runtime releases](https://github.com/microsoft/onnxruntime/releases).
  - macOS via Homebrew: `brew install onnxruntime`
- **ffmpeg** (Optional): Required only for `.mp3` output or merging MP3 chunks.
  - macOS via Homebrew: `brew install ffmpeg`

## Installation

1. Clone the repository:
```bash
git clone https://github.com/chasedputnam/go-kokoro-tts.git
cd go-kokoro-tts
```

2. Download dependencies and build the CLI:
```bash
go mod tidy
go build -o kokoro ./cmd/kokoro
```

3. Optionally build the gRPC TTS sidecar:
```bash
go build -o tts-server ./cmd/tts-server
```

### Download Model Files

You must provide the model and voice profiles. Download the Kokoro ONNX model and the voice profile bin files.

```bash
# Download the model
wget https://github.com/nazdridoy/kokoro-tts/releases/download/v1.0.0/kokoro-v0_19.onnx

# Prepare a voice directory
mkdir -p voices
cd voices
wget https://github.com/nazdridoy/kokoro-tts/releases/download/v1.0.0/voices-v1.0.bin

# Optionally, provide a vocab.json for the Tokenizer to map IPA to correct tokens
# wget https://github.com/nazdridoy/kokoro-tts/releases/download/v1.0.0/vocab.json
```

## Usage

Run the compiled binary. By default, it expects `kokoro-v0_19.onnx` in the current directory and Voice Profiles in `./voices/`.

```bash
# Basic synthesis to WAV
./kokoro --text "Hello, welcome to the Go implementation of Kokoro TTS." --out output.wav

# Voice blending and streaming
./kokoro --text "This is a blended voice." --voice "af_sarah:60,am_adam:40" --stream

# Parse an EPUB and save each chunk as a separate MP3
./kokoro --text book.epub --split-output ./audiobook/ --format mp3

# Merge previously saved chunks into one file per chapter
./kokoro --merge-chunks --split-output ./audiobook/ --format mp3 --out ./audiobook/merged

# Pipe from stdin
echo "Hello from standard input." | ./kokoro --text "-" --stream
```

### Options

| Flag | Default | Description |
|------|---------|-------------|
| `--text <str>` | `"Hello, welcome to go-kokoro-tts."` | Text to synthesize, or path to `.txt`, `.epub`, `.pdf`, or `-` for stdin |
| `--model <path>` | `kokoro-v0_19.onnx` | Path to ONNX model file |
| `--lib <path>` | `/usr/local/lib/libonnxruntime.so` | Path to ONNX runtime shared library |
| `--voice <str>` | `af_heart` | Voice Profile name, or blend string like `voiceA:60,voiceB:40` |
| `--voice-dir <dir>` | `voices` | Directory containing voice `.bin` profiles |
| `--vocab <path>` | _(none)_ | Path to `vocab.json` for the Tokenizer (uses built-in Kokoro vocab if omitted) |
| `--out <path>` | `output` | Output file path (extension added automatically) |
| `--format <str>` | `wav` | Audio format: `wav` or `mp3` |
| `--split-output <dir>` | _(none)_ | Save each synthesized chunk as a separate file in this directory |
| `--merge-chunks` | `false` | Merge existing chunk files in `--split-output` into one file per chapter (skips synthesis) |
| `--stream` | `false` | Stream audio directly to system speakers instead of saving to file |
| `--speed <float>` | `1.0` | Speech speed (0.5–2.0) |
| `--cuda` | `false` | Enable CUDA GPU acceleration |
| `--coreml` | `false` | Enable CoreML acceleration (macOS) |

### Chunking and Merging Workflow

For long documents, use `--split-output` to synthesize and save each chunk individually. This allows resuming interrupted jobs — chunks that already exist are skipped. Once all chunks are generated, use `--merge-chunks` to concatenate them:

```bash
# Step 1: Synthesize (can be interrupted and resumed)
./kokoro --text book.epub --split-output ./chunks/ --format wav

# Step 2: Merge chunks into one file per chapter
./kokoro --merge-chunks --split-output ./chunks/ --format wav --out ./output/book
```

Chunk files are named `chapter_NNN_chunk_NNNN.<format>` and merged files are written as `chapter_NNN.<format>` (or using `--out` as the base path).

---

## gRPC TTS Sidecar

The `tts-server` binary exposes the full synthesis pipeline as a gRPC service. This is useful when multiple applications need TTS simultaneously — for example, running several AI Radio FM stations on one machine — without loading a separate ONNX engine per process.

The sidecar loads the model once at startup and serializes concurrent requests through the existing `ONNXEngine` mutex. Clients receive raw float32 PCM audio bytes and write WAV files locally, keeping the server stateless.

### Build

```bash
go build -o tts-server ./cmd/tts-server
```

### Start the sidecar

```bash
./tts-server \
  --addr :50051 \
  --lib /opt/homebrew/lib/libonnxruntime.dylib \
  --model kokoro-v0_19.onnx \
  --voice-dir voices \
  --coreml
```

### Sidecar flags

| Flag | Default | Description |
|------|---------|-------------|
| `--addr` | `:50051` | gRPC listen address |
| `--lib` | `/usr/local/lib/libonnxruntime.so` | Path to ONNX runtime shared library |
| `--model` | `kokoro-v0_19.onnx` | Path to Kokoro ONNX model |
| `--voice-dir` | `voices` | Directory containing voice `.bin` profiles |
| `--coreml` | `false` | Enable CoreML acceleration (macOS) |
| `--cuda` | `false` | Enable CUDA GPU acceleration |

### Proto definition

The service is defined in `proto/tts/tts.proto`:

```protobuf
service TTSService {
  rpc Synthesize (SynthesizeRequest) returns (SynthesizeResponse);
}

message SynthesizeRequest {
  string text       = 1; // Raw text to synthesize
  string voice_name = 2; // Voice profile name (e.g. "af_heart")
  string lang_code  = 3; // espeak-ng language code (default "en-us")
  float  speed      = 4; // Speech speed multiplier (default 1.0)
}

message SynthesizeResponse {
  bytes audio_pcm   = 1; // Raw little-endian float32 PCM, 24kHz mono
  int32 sample_rate = 2; // Always 24000
}
```

`audio_pcm` contains raw IEEE 754 little-endian float32 samples at 24kHz mono. Decode with `encoding/binary` and `math.Float32frombits`, then pass directly to any WAV writer.

### Calling the sidecar from Go

The generated client package is at `github.com/chasedputnam/go-kokoro-tts/proto/tts`. A reference client implementation is available in `ai-radio-fm` at `generator/grpc_tts.go`.

```go
import (
    ttspb "github.com/chasedputnam/go-kokoro-tts/proto/tts"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
)

conn, _ := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
defer conn.Close()

client := ttspb.NewTTSServiceClient(conn)

resp, err := client.Synthesize(ctx, &ttspb.SynthesizeRequest{
    Text:      "Hello from the gRPC sidecar.",
    VoiceName: "af_heart",
    LangCode:  "en-us",
    Speed:     1.0,
})
// resp.AudioPcm contains raw float32 LE bytes at 24kHz
```

### Concurrency and performance

The sidecar serializes all synthesis requests through the ONNX engine mutex. Synthesis of a typical 600-word script takes 10–30 seconds on CPU. With multiple callers, requests queue — plan for up to `N × 30s` worst-case latency with N concurrent stations. The gRPC client in `ai-radio-fm` applies a 120-second deadline per request to accommodate this.

For lower latency under heavy load, run the sidecar with `--coreml` (macOS) or `--cuda` (Linux/Windows with NVIDIA GPU).

---

## Using as a Go Library

The core of this project is the `api.Pipeline`, designed to be thread-safe and easily embeddable in other Go applications.

```go
package main

import (
	"log"
	"github.com/chasedputnam/go-kokoro-tts/pkg/api"
	"github.com/chasedputnam/go-kokoro-tts/pkg/model"
	"github.com/chasedputnam/go-kokoro-tts/pkg/text"
	"github.com/chasedputnam/go-kokoro-tts/pkg/voice"
	"github.com/chasedputnam/go-kokoro-tts/pkg/audio"
)

func main() {
	opts := model.EngineOptions{UseCoreML: true}
	engine, _ := model.NewONNXEngine("/path/to/libonnxruntime.dylib", "kokoro-v0_19.onnx", opts)
	defer engine.Close()

	// vocab is optional — pass nil to use the built-in Kokoro vocabulary
	pipeline := api.NewPipeline(
		text.NewBasicEnglishNormalizer(),
		text.NewESpeakPhonemizer(),
		text.NewTokenizer(nil),
		engine,
	)

	vLoader := voice.NewBinaryVoiceLoader("voices")
	profile, _ := vLoader.Load("af_heart") // or use voice.BlendVoices()

	samples, _ := pipeline.Synthesize("Hello world", "en-us", profile, 1.0)
	audio.WriteWAV("output.wav", samples, 24000)
}
```
