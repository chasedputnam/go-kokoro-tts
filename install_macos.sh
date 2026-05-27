#!/bin/bash

# install_macos.sh
# Automates the setup of go-kokoro-tts on macOS

set -e

echo "Starting macOS installation for go-kokoro-tts..."

# 1. Check for Homebrew
if ! command -v brew &> /dev/null; then
    echo "Error: Homebrew is not installed. Please install it first from https://brew.sh/"
    exit 1
fi

# 2. Install dependencies
echo "Installing dependencies via Homebrew..."
brew install espeak-ng onnxruntime ffmpeg

# 3. Download Model
if [ ! -f "kokoro-v0_19.onnx" ]; then
    echo "Downloading Kokoro ONNX model..."
    curl -L -o kokoro-v0_19.onnx "https://github.com/nazdridoy/kokoro-tts/releases/download/v1.0.0/kokoro-v0_19.onnx"
else
    echo "Kokoro ONNX model already exists, skipping download."
fi

# 4. Download Voice Profiles
mkdir -p voices
if [ ! -f "voices/voices-v1.0.bin" ]; then
    echo "Downloading Voice Profiles..."
    curl -L -o voices/voices-v1.0.bin "https://github.com/nazdridoy/kokoro-tts/releases/download/v1.0.0/voices-v1.0.bin"
else
    echo "Voice profiles already exist, skipping download."
fi

# 5. Compile the Go binary
echo "Compiling the go-kokoro-tts binary..."
go mod tidy
go build -o kokoro ./cmd/kokoro

echo "Installation complete! You can now run the CLI using ./kokoro"
