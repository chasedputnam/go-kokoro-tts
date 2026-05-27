# Changelog

All notable changes to go-kokoro-tts are documented here.

Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

---

## [1.0.0] - 2025-05-13

### Added
- Native Go TTS pipeline using Kokoro-82M ONNX model via `onnxruntime_go`
- `espeak-ng` phonemizer integration (`pkg/text/phonemizer.go`)
- Advanced text normalizer — expands digits, abbreviations, and common symbols (`pkg/text/normalizer.go`)
- IPA tokenizer with optional `vocab.json` override (`pkg/text/tokenizer.go`)
- Automatic text chunker to stay within ONNX model token limits (`pkg/text/chunker.go`)
- Voice profile loader with support for `.bin` files (`pkg/voice/loader.go`)
- Voice blending — mix multiple profiles with percentage weights (e.g. `af_sarah:60,am_adam:40`)
- Document parsers for `.epub`, `.pdf`, and `.txt` files with chapter extraction (`pkg/document/`)
- WAV encoder (`pkg/audio/wav.go`)
- MP3 encoder via `ffmpeg` subprocess (`pkg/audio/mp3.go`)
- Real-time audio streaming to system speakers via `oto` (`pkg/audio/stream.go`)
- `--split-output` flag to save each chunk as a separate file
- `--merge-chunks` flag to concatenate saved chunks into one file per chapter
- `stdin` support via `--text -`
- GPU acceleration flags: `--cuda` (CUDA) and `--coreml` (macOS CoreML)
- gRPC TTS sidecar (`cmd/tts-server`) — exposes synthesis pipeline over gRPC at `:50051`
- Protobuf service definition (`proto/tts/tts.proto`) with `Synthesize` RPC returning raw PCM at 24 kHz
- `install_macos.sh` — one-step macOS setup via Homebrew
- Full test suite across all packages (`*_test.go`)
- `CONTEXT.md` — canonical domain vocabulary for the codebase

### CLI flags (`cmd/kokoro`)
| Flag | Default | Description |
|------|---------|-------------|
| `--text` | `"Hello, welcome to go-kokoro-tts."` | Text, file path, or `-` for stdin |
| `--model` | `kokoro-v0_19.onnx` | Path to ONNX model |
| `--lib` | `/usr/local/lib/libonnxruntime.so` | Path to ONNX runtime shared library |
| `--voice` | `af_heart` | Voice profile name or blend spec |
| `--voice-dir` | `voices` | Directory containing voice `.bin` profiles |
| `--out` | `output` | Output file path (without extension) |
| `--format` | `wav` | Output format: `wav` or `mp3` |
| `--speed` | `1.0` | Speech speed multiplier |
| `--stream` | `false` | Stream audio to speakers instead of saving |
| `--split-output` | `""` | Directory to save per-chunk files |
| `--merge-chunks` | `false` | Merge existing chunk files (no synthesis) |
| `--cuda` | `false` | Enable CUDA GPU acceleration |
| `--coreml` | `false` | Enable CoreML acceleration (macOS) |
| `--vocab` | `""` | Path to `vocab.json` for tokenizer |

---

[Unreleased]: https://github.com/chasedputnam/go-kokoro-tts/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/chasedputnam/go-kokoro-tts/releases/tag/v1.0.0
