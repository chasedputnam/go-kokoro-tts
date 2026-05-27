# Contributing to go-kokoro-tts

Thanks for your interest in contributing! This guide covers everything you need to get started.

## Ways to Contribute

- **Report bugs** — open a [Bug Report](https://github.com/chasedputnam/go-kokoro-tts/issues/new?template=bug_report.yml)
- **Request features** — open a [Feature Request](https://github.com/chasedputnam/go-kokoro-tts/issues/new?template=feature_request.yml)
- **Submit pull requests** — bug fixes, new features, documentation improvements
- **Improve docs** — fix typos, clarify setup steps, add examples

## Development Setup

### Prerequisites

- Go 1.24+
- `espeak-ng` (required for phonemization)
- `onnxruntime` shared library (for inference)
- `ffmpeg` (optional, for MP3 encoding)
- `kokoro-v0_19.onnx` model file
- Voice `.bin` profiles in a `voices/` directory

On macOS, the `install_macos.sh` script handles all of the above:

```bash
bash install_macos.sh
```

### Getting Started

```bash
git clone https://github.com/chasedputnam/go-kokoro-tts.git
cd go-kokoro-tts

# Download dependencies
go mod download

# Build the CLI
go build -o kokoro ./cmd/kokoro

# Build the gRPC sidecar
go build -o tts-server ./cmd/tts-server

# Run tests
go test ./...
```

### Project Structure

```
go-kokoro-tts/
├── cmd/
│   ├── kokoro/         # CLI binary — text/file → audio
│   └── tts-server/     # gRPC TTS sidecar server
├── pkg/
│   ├── api/            # Pipeline orchestration and interfaces
│   ├── audio/          # WAV/MP3 encoding, audio streaming (oto)
│   ├── document/       # EPUB, PDF, TXT parsers
│   ├── model/          # ONNX inference engine wrapper
│   ├── text/           # Normalizer, phonemizer, tokenizer, chunker, vocab loader
│   └── voice/          # Voice profile loader and blending
├── proto/              # Protobuf definitions and generated gRPC code
├── voices/             # Voice .bin profiles (not tracked in git)
├── install_macos.sh    # macOS one-step setup script
├── CONTEXT.md          # Canonical domain vocabulary for this codebase
└── go.mod
```

### Makefile / Build Commands

```bash
# Build CLI for local platform
go build -o kokoro ./cmd/kokoro

# Build gRPC sidecar
go build -o tts-server ./cmd/tts-server

# Run all tests
go test ./...

# Run tests with race detection
go test -race ./...

# Run linter
go vet ./...
```

## Making Changes

1. **Fork** the repository and create a branch from `main`:
   ```bash
   git checkout -b fix/describe-your-change
   ```

2. **Make your changes.** Keep commits focused — one logical change per commit.

3. **Run tests and lint** before pushing:
   ```bash
   go vet ./...
   go test -race ./...
   go mod tidy
   ```

4. **Open a pull request** against `main`. Fill out the PR template — describe what changed and how you tested it.

## Branch Naming

| Type | Pattern | Example |
|------|---------|---------|
| Bug fix | `fix/short-description` | `fix/epub-chapter-parse` |
| Feature | `feat/short-description` | `feat/voice-blending-weights` |
| Docs | `docs/short-description` | `docs/grpc-sidecar-example` |
| Chore | `chore/short-description` | `chore/update-onnxruntime` |

## Code Conventions

- Follow standard Go formatting — run `gofmt` before committing
- Use the domain vocabulary defined in [CONTEXT.md](CONTEXT.md) for all type and function names
- Keep package responsibilities focused: `text/` for text processing, `audio/` for encoding, `document/` for parsing — don't cross boundaries
- Add or update tests for any logic changes; test files live alongside source files (`*_test.go`)
- Avoid adding new dependencies unless necessary; discuss in an issue first
- The `espeak-ng` subprocess is invoked via `text.NewESpeakPhonemizer()` — keep all subprocess handling inside `pkg/text/`

## Commit Messages

Use the [Conventional Commits](https://www.conventionalcommits.org/) style:

```
feat: add SSML input support
fix: handle empty phoneme output from espeak-ng
docs: add voice blending example to README
chore: bump onnxruntime_go to v1.31.0
test: add chunker edge case for single-token input
```

## Security Issues

Do **not** open a public issue for security vulnerabilities. See [SECURITY.md](SECURITY.md) for the private reporting process.

## License

By contributing, you agree that your contributions will be licensed under the [MIT License](LICENSE).
