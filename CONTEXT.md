# Domain Concepts & Vocabulary

This document defines the canonical vocabulary for all domain concepts in the `go-kokoro-tts` codebase. All package names, type names, and function names MUST align with the terms defined here.

## Core Concepts

| Term | Definition |
| :--- | :--- |
| **Pipeline** | The central orchestrator (`api.Pipeline`) that manages the flow of data from raw text to generated audio by coordinating the Normalizer, Phonemizer, Tokenizer, and Inference Engine. |
| **Normalizer** | A component (`api.TextNormalizer`) responsible for cleaning raw input text. This includes expanding abbreviations, collapsing whitespace, and converting numbers to words (e.g., "123" to "one hundred twenty-three"). |
| **Phonemizer** | A component (`api.Phonemizer`) that translates normalized text into an International Phonetic Alphabet (IPA) representation. Primarily implemented using the `espeak-ng` binary. |
| **Tokenizer** | A component (`api.Tokenizer`) that maps a sequence of IPA phonemes (runes) into an array of integer token IDs based on a predefined vocabulary map. |
| **Inference Engine** | The neural network executor (`api.InferenceEngine`, implemented as `model.ONNXEngine`) that runs the Kokoro ONNX model, taking token IDs and a Voice Profile to synthesize raw audio samples. |
| **Voice Profile** | A style vector (`api.VoiceProfile`, representing a `[]float32` tensor) that determines the tone, accent, and characteristics of the synthesized speech. |
| **Voice Blender** | A mathematical process (`voice.BlendVoices`) that interpolates multiple Voice Profiles based on defined percentage weights to create a novel, composite Voice Profile. |
| **Chunker** | A utility (`text.Chunker`) that segments long text inputs into smaller `Chunk` units (typically sentences) to ensure they do not exceed the token limits of the Inference Engine. |
| **Document Parser** | A component (`document.Parser`) that extracts raw text and structural metadata (like Chapters) from files such as `.epub`, `.pdf`, or `.txt`. |
| **Audio Router** | The internal logic responsible for handling the synthesized raw audio samples. It can stream playback (`audio.StreamWAV`) or encode and write the audio to disk via `audio.WriteWAV` or `audio.WriteMP3` (using `ffmpeg`). |

## Core Data Structures

- **`api.VoiceProfile`**: A type alias for `[]float32` representing the loaded binary voice style vector.
- **`document.Chapter`**: A struct containing a `Title` and `Text` field, representing a distinct section of a parsed document (e.g., an EPUB chapter or a PDF page).
- **`model.EngineOptions`**: Configuration flags for the `ONNXEngine` specifying hardware acceleration execution providers (e.g., `UseCUDA`, `UseCoreML`).
- **`map[rune]int64`**: The canonical representation of the Tokenizer's vocabulary, mapping individual IPA characters to their respective integer IDs.

## Vocabulary & Conventions

- **Synthesize**: The process of converting text to audio (used in `Pipeline.Synthesize` and `InferenceEngine.Synthesize`). Avoid terms like "Generate" or "Speak" for core API methods.
- **Chunk**: A string of text that is guaranteed to be within the `maxLength` limits for processing.
- **Token IDs**: Slices of `int64` (`[]int64`).
- **Audio Samples**: Slices of `float32` (`[]float32`) representing raw PCM data before it is scaled to `int16` and encoded into WAV or MP3.
