#!/bin/bash

# test_install.sh
# Verifies the installation and synthesizes a test audio file

set -e

echo "Running installation tests..."

# 1. Verify Homebrew ONNX path
LIB_PATH="/opt/homebrew/lib/libonnxruntime.dylib"
if [ ! -f "$LIB_PATH" ]; then
    echo "Error: ONNX runtime library not found at $LIB_PATH."
    echo "Ensure you have run 'brew install onnxruntime' and are on Apple Silicon."
    echo "If on Intel Mac, the path may be /usr/local/lib/libonnxruntime.dylib."
    exit 1
fi

# 2. Verify compiled binary
if [ ! -f "./kokoro" ]; then
    echo "Error: Compiled 'kokoro' binary not found. Please run install_macos.sh first."
    exit 1
fi

# 3. Verify Model and Voices
if [ ! -f "kokoro-v0_19.onnx" ]; then
    echo "Error: Model file 'kokoro-v0_19.onnx' not found."
    exit 1
fi

if [ ! -f "voices/voices-v1.0.bin" ]; then
    echo "Error: Voice profile 'voices/voices-v1.0.bin' not found."
    exit 1
fi

# 4. Determine format based on ffmpeg presence
FORMAT="wav"
if command -v ffmpeg &> /dev/null; then
    echo "ffmpeg found, will output as MP3."
    FORMAT="mp3"
else
    echo "ffmpeg not found, falling back to WAV output."
fi

# 5. Run a test synthesis
OUTPUT_FILE="test_output.$FORMAT"
TEST_TEXT="Hello! This is a test synthesis from the Go Kokoro TTS engine on macOS"

echo "Synthesizing test audio to $OUTPUT_FILE..."
./kokoro --text "$TEST_TEXT" --lib "$LIB_PATH" --format "$FORMAT" --out "test_output"

if [ -f "$OUTPUT_FILE" ]; then
    echo "Success! Audio synthesized and saved to $OUTPUT_FILE."
    echo "You can play it using 'afplay $OUTPUT_FILE'."
else
    echo "Error: Synthesis completed but $OUTPUT_FILE was not created."
    exit 1
fi
