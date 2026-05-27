# Security Policy

## Supported Versions

| Version | Supported |
|---------|-----------|
| latest  | ✅        |

## Reporting a Vulnerability

**Please do not report security vulnerabilities through public GitHub issues.**

Use GitHub's private vulnerability reporting:

1. Go to the [Security tab](https://github.com/chasedputnam/go-kokoro-tts/security) of this repository
2. Click **"Report a vulnerability"**
3. Fill in the details and submit

You can expect:
- **Acknowledgement** within 48 hours
- **Status update** within 7 days
- **Resolution or mitigation** as quickly as possible depending on severity

## What to Include

- Type of vulnerability (e.g. path traversal, command injection, unsafe deserialization)
- Full paths of affected source files
- Steps to reproduce
- Proof-of-concept or exploit code (if available)
- Impact assessment

## Scope

This project processes local files (`.txt`, `.epub`, `.pdf`) and invokes `espeak-ng` as a subprocess. Relevant attack surfaces include:

- File path handling in document parsers
- Subprocess invocation via `espeak-ng`
- ONNX model loading via `onnxruntime_go`
- gRPC server input handling in `tts-server`

## Preferred Languages

English.
