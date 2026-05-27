package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/chasedputnam/go-kokoro-tts/pkg/api"
	"github.com/chasedputnam/go-kokoro-tts/pkg/audio"
	"github.com/chasedputnam/go-kokoro-tts/pkg/document"
	"github.com/chasedputnam/go-kokoro-tts/pkg/model"
	"github.com/chasedputnam/go-kokoro-tts/pkg/text"
	"github.com/chasedputnam/go-kokoro-tts/pkg/voice"
)

func main() {
	var (
		textInput   string
		modelPath   string
		libPath     string
		voiceName   string
		voiceDir    string
		outPath     string
		splitOutput string
		mergeChunks bool
		speed       float64
		stream      bool
		format      string
		useCUDA     bool
		useCoreML   bool
		vocabPath   string
	)

	flag.StringVar(&textInput, "text", "Hello, welcome to go-kokoro-tts.", "Text to synthesize, or path to .txt, .epub, .pdf file, or '-' for stdin")
	flag.StringVar(&modelPath, "model", "kokoro-v0_19.onnx", "Path to ONNX model file")
	flag.StringVar(&libPath, "lib", "/usr/local/lib/libonnxruntime.so", "Path to ONNX runtime shared library")
	flag.StringVar(&voiceName, "voice", "af_heart", "Voice profile name")
	flag.StringVar(&voiceDir, "voice-dir", "voices", "Directory containing voice .bin profiles")
	flag.StringVar(&outPath, "out", "output", "Path for output audio file")
	flag.StringVar(&splitOutput, "split-output", "", "Directory to save split chapter chunks")
	flag.BoolVar(&mergeChunks, "merge-chunks", false, "Merge chunk files in --split-output into one file per chapter (skips synthesis)")
	flag.Float64Var(&speed, "speed", 1.0, "Speech speed")
	flag.BoolVar(&stream, "stream", false, "Stream audio directly to system speakers instead of saving to file")
	flag.StringVar(&format, "format", "wav", "Audio format: wav or mp3")
	flag.BoolVar(&useCUDA, "cuda", false, "Enable CUDA GPU acceleration")
	flag.BoolVar(&useCoreML, "coreml", false, "Enable CoreML acceleration (macOS)")
	flag.StringVar(&vocabPath, "vocab", "", "Path to the vocab.json file")
	flag.Parse()

	// --merge-chunks mode: read existing chunk files from --split-output and
	// concatenate them into one file per chapter. No synthesis is performed.
	if mergeChunks {
		if splitOutput == "" {
			log.Fatal("--merge-chunks requires --split-output to be set")
		}
		if err := mergeChunkFiles(splitOutput, outPath, format); err != nil {
			log.Fatalf("Failed to merge chunks: %v", err)
		}
		log.Println("Done.")
		return
	}

	// Initialize components
	log.Println("Initializing normalizer...")
	normalizer := text.NewBasicEnglishNormalizer()

	log.Println("Initializing phonemizer (requires espeak-ng)...")
	phonemizer := text.NewESpeakPhonemizer()

	var vocab map[rune]int64
	if vocabPath != "" {
		log.Printf("Loading vocabulary from %s...\n", vocabPath)
		var err error
		vocab, err = text.LoadVocabulary(vocabPath)
		if err != nil {
			log.Fatalf("Failed to load vocabulary: %v", err)
		}
	} else {
		log.Println("No --vocab provided, using default Kokoro vocabulary.")
		// Passing nil will trigger NewTokenizer to use DefaultKokoroVocab
	}
	tokenizer := text.NewTokenizer(vocab)

	log.Println("Initializing voice loader...")
	vLoader := voice.NewBinaryVoiceLoader(voiceDir)

	// Gracefully exit if required files are not found.
	if _, err := os.Stat(libPath); os.IsNotExist(err) {
		log.Printf("ONNX runtime library not found at %s. Please install it or specify --lib. Exiting.\n", libPath)
		return
	}

	if _, err := os.Stat(modelPath); os.IsNotExist(err) {
		log.Printf("Kokoro ONNX model not found at %s. Please download it or specify --model. Exiting.\n", modelPath)
		return
	}

	log.Println("Loading ONNX engine...")
	engineOpts := model.EngineOptions{
		UseCUDA:   useCUDA,
		UseCoreML: useCoreML,
	}
	engine, err := model.NewONNXEngine(libPath, modelPath, engineOpts)
	if err != nil {
		log.Fatalf("Failed to initialize ONNX engine: %v", err)
	}
	defer engine.Close()

	log.Printf("Loading voice profile(s) from '%s'...", voiceName)

	// Parse voiceName for blending (e.g., "af_sarah:60,am_adam:40" or just "af_sarah")
	voiceParts := strings.Split(voiceName, ",")
	var profiles []api.VoiceProfile
	var weights []float32

	for _, part := range voiceParts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		nameAndWeight := strings.Split(part, ":")
		name := nameAndWeight[0]
		weight := float32(100.0) // default weight

		if len(nameAndWeight) > 1 {
			w, err := strconv.ParseFloat(nameAndWeight[1], 32)
			if err == nil {
				weight = float32(w)
			}
		}

		p, err := vLoader.Load(name)
		if err != nil {
			log.Fatalf("Failed to load voice profile %q: %v", name, err)
		}

		profiles = append(profiles, p)
		weights = append(weights, weight)
	}

	var profile api.VoiceProfile
	if len(profiles) == 1 {
		profile = profiles[0]
	} else if len(profiles) > 1 {
		profile, err = voice.BlendVoices(profiles, weights)
		if err != nil {
			log.Fatalf("Failed to blend voices: %v", err)
		}
	} else {
		log.Fatalf("No valid voices specified")
	}

	pipeline := api.NewPipeline(normalizer, phonemizer, tokenizer, engine)

	var chapters []document.Chapter

	if textInput == "-" {
		log.Println("Reading from stdin...")
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			log.Fatalf("Failed to read from stdin: %v", err)
		}
		chapters = append(chapters, document.Chapter{Title: "stdin", Text: string(data)})
	} else if strings.HasSuffix(strings.ToLower(textInput), ".epub") {
		log.Printf("Parsing EPUB: %s\n", textInput)
		parser := document.NewEPUBParser()
		chapters, err = parser.Parse(textInput)
		if err != nil {
			log.Fatalf("Failed to parse EPUB: %v", err)
		}
	} else if strings.HasSuffix(strings.ToLower(textInput), ".pdf") {
		log.Printf("Parsing PDF: %s\n", textInput)
		parser := document.NewPDFParser()
		chapters, err = parser.Parse(textInput)
		if err != nil {
			log.Fatalf("Failed to parse PDF: %v", err)
		}
	} else if strings.HasSuffix(strings.ToLower(textInput), ".txt") {
		log.Printf("Parsing TXT: %s\n", textInput)
		data, err := os.ReadFile(textInput)
		if err != nil {
			log.Fatalf("Failed to read txt file: %v", err)
		}
		chapters = append(chapters, document.Chapter{Title: filepath.Base(textInput), Text: string(data)})
	} else {
		// Treat as raw text
		chapters = append(chapters, document.Chapter{Title: "raw_text", Text: textInput})
	}

	if splitOutput != "" {
		err := os.MkdirAll(splitOutput, 0755)
		if err != nil {
			log.Fatalf("Failed to create split-output directory: %v", err)
		}
	}

	// 500 is a safe chunk size for the Kokoro ONNX model (max ~510 tokens).
	chunker := text.NewChunker(500)

	for cIdx, chapter := range chapters {
		log.Printf("Processing chapter %d: %s\n", cIdx+1, chapter.Title)
		chunks := chunker.Chunk(chapter.Text)

		var chapterAudio []float32

		for i, chunkText := range chunks {
			if strings.TrimSpace(chunkText) == "" {
				continue
			}

			audioData, err := pipeline.Synthesize(chunkText, "en-us", profile, float32(speed))
			if err != nil {
				log.Printf("Warning: Failed to synthesize chunk %d: %v", i+1, err)
				continue
			}

			if len(audioData) == 0 {
				continue
			}

			if stream {
				err = audio.StreamWAV(audioData, 24000)
				if err != nil {
					log.Printf("Warning: Failed to stream chunk %d: %v", i+1, err)
				}
			} else if splitOutput != "" {
				// Save each chunk as a separate file inside the split-output directory.
				chunkPath := filepath.Join(splitOutput, fmt.Sprintf("chapter_%03d_chunk_%04d.%s", cIdx+1, i+1, format))
				log.Printf("Writing chunk %d to %s...\n", i+1, chunkPath)
				if format == "mp3" {
					err = audio.WriteMP3(chunkPath, audioData, 24000)
				} else {
					err = audio.WriteWAV(chunkPath, audioData, 24000)
				}
				if err != nil {
					log.Printf("Warning: Failed to write chunk %d: %v", i+1, err)
				}
			} else {
				chapterAudio = append(chapterAudio, audioData...)
			}
		}

		// Save the merged audio for the chapter when not streaming or splitting.
		if !stream && splitOutput == "" && len(chapterAudio) > 0 {
			finalPath := outPath
			if len(chapters) > 1 {
				finalPath = fmt.Sprintf("%s_chapter_%03d", outPath, cIdx+1)
			}
			if !strings.HasSuffix(strings.ToLower(finalPath), "."+format) {
				finalPath += "." + format
			}

			log.Printf("Writing output to %s...\n", finalPath)
			if format == "mp3" {
				err = audio.WriteMP3(finalPath, chapterAudio, 24000)
			} else {
				err = audio.WriteWAV(finalPath, chapterAudio, 24000)
			}
			if err != nil {
				log.Fatalf("Failed to write %s file: %v", format, err)
			}
		}
	}

	log.Println("Done.")
}

// mergeChunkFiles reads all chunk files from splitOutputDir, groups them by
// chapter prefix, concatenates the audio, and writes one merged file per chapter
// into splitOutputDir named chapter_NNN.<format>.
func mergeChunkFiles(splitOutputDir, outPath, format string) error {
	entries, err := os.ReadDir(splitOutputDir)
	if err != nil {
		return fmt.Errorf("failed to read split-output directory %q: %w", splitOutputDir, err)
	}

	// Collect chunk files matching the naming pattern chapter_NNN_chunk_NNNN.<format>
	type chunkFile struct {
		chapter int
		chunk   int
		path    string
	}
	var chunkFiles []chunkFile

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(name, "."+format) {
			continue
		}
		var chapterIdx, chunkIdx int
		// Pattern: chapter_NNN_chunk_NNNN.<format>
		_, scanErr := fmt.Sscanf(name, "chapter_%03d_chunk_%04d", &chapterIdx, &chunkIdx)
		if scanErr != nil {
			continue
		}
		chunkFiles = append(chunkFiles, chunkFile{
			chapter: chapterIdx,
			chunk:   chunkIdx,
			path:    filepath.Join(splitOutputDir, name),
		})
	}

	if len(chunkFiles) == 0 {
		return fmt.Errorf("no chunk files found in %q matching chapter_NNN_chunk_NNNN.%s", splitOutputDir, format)
	}

	// Sort by chapter then chunk index
	sort.Slice(chunkFiles, func(i, j int) bool {
		if chunkFiles[i].chapter != chunkFiles[j].chapter {
			return chunkFiles[i].chapter < chunkFiles[j].chapter
		}
		return chunkFiles[i].chunk < chunkFiles[j].chunk
	})

	// Group by chapter
	chapterMap := make(map[int][]string)
	for _, cf := range chunkFiles {
		chapterMap[cf.chapter] = append(chapterMap[cf.chapter], cf.path)
	}

	// Get sorted chapter indices
	var chapterIndices []int
	for idx := range chapterMap {
		chapterIndices = append(chapterIndices, idx)
	}
	sort.Ints(chapterIndices)

	for _, chapterIdx := range chapterIndices {
		paths := chapterMap[chapterIdx]
		log.Printf("Merging %d chunks for chapter %03d...\n", len(paths), chapterIdx)

		var merged []float32
		for _, p := range paths {
			samples, err := audio.ReadWAVSamples(p)
			if err != nil {
				return fmt.Errorf("failed to read chunk %q: %w", p, err)
			}
			merged = append(merged, samples...)
		}

		// Determine output path: use outPath as base if provided, else write into splitOutputDir
		var mergedPath string
		base := outPath
		if base == "" || base == "output" {
			base = filepath.Join(splitOutputDir, fmt.Sprintf("chapter_%03d", chapterIdx))
		} else if len(chapterIndices) > 1 {
			base = fmt.Sprintf("%s_chapter_%03d", outPath, chapterIdx)
		}
		if !strings.HasSuffix(strings.ToLower(base), "."+format) {
			mergedPath = base + "." + format
		} else {
			mergedPath = base
		}

		log.Printf("Writing merged chapter to %s...\n", mergedPath)
		if format == "mp3" {
			err = audio.WriteMP3(mergedPath, merged, 24000)
		} else {
			err = audio.WriteWAV(mergedPath, merged, 24000)
		}
		if err != nil {
			return fmt.Errorf("failed to write merged file %q: %w", mergedPath, err)
		}
	}

	return nil
}
