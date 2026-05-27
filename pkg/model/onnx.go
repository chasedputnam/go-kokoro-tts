package model

import (
	"fmt"
	"sync"

	"github.com/chasedputnam/go-kokoro-tts/pkg/api"
	ort "github.com/yalue/onnxruntime_go"
)

// kokoroStyleDim is the dimensionality of the Kokoro voice style vector.
const kokoroStyleDim = 256

// EngineOptions configures hardware acceleration for the ONNX runtime.
type EngineOptions struct {
	UseCUDA   bool
	UseCoreML bool
}

// ONNXEngine wraps the onnxruntime_go session to provide thread-safe inference for Kokoro.
type ONNXEngine struct {
	session *ort.DynamicAdvancedSession
	mu      sync.Mutex // Depending on the model, session.Run may be thread-safe, but we protect session lifecycle.
}

// NewONNXEngine initializes the ONNX environment and loads the model.
// sharedLibPath is the path to the onnxruntime shared library (.so, .dylib, .dll).
// modelPath is the path to the Kokoro .onnx model.
func NewONNXEngine(sharedLibPath, modelPath string, opts EngineOptions) (*ONNXEngine, error) {
	ort.SetSharedLibraryPath(sharedLibPath)
	err := ort.InitializeEnvironment()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize ONNX environment: %w", err)
	}

	inputNames := []string{"tokens", "style", "speed"}
	outputNames := []string{"audio"}

	var session *ort.DynamicAdvancedSession
	var createErr error

	// Helper to create session with specific options
	tryCreate := func(sessionOpts *ort.SessionOptions) error {
		var err error
		session, err = ort.NewDynamicAdvancedSession(modelPath, inputNames, outputNames, sessionOpts)
		return err
	}

	// Try with GPU options if requested
	if opts.UseCUDA || opts.UseCoreML {
		sessionOpts, err := ort.NewSessionOptions()
		if err == nil {
			if opts.UseCUDA {
				err = sessionOpts.AppendExecutionProviderCUDA(nil)
			} else if opts.UseCoreML {
				err = sessionOpts.AppendExecutionProviderCoreML(0)
			}

			if err == nil {
				createErr = tryCreate(sessionOpts)
			}
			sessionOpts.Destroy()
		} else {
			createErr = err
		}
	}

	// Fallback to CPU if GPU failed or wasn't requested
	if session == nil {
		if opts.UseCUDA || opts.UseCoreML {
			// Log fallback (in a real app, use a proper logger)
			fmt.Printf("Warning: GPU provider failed (%v), falling back to CPU\n", createErr)
		}
		
		sessionOpts, err := ort.NewSessionOptions()
		if err != nil {
			return nil, fmt.Errorf("failed to create CPU session options: %w", err)
		}
		createErr = tryCreate(sessionOpts)
		sessionOpts.Destroy()
	}

	if createErr != nil && session == nil {
		return nil, fmt.Errorf("failed to create ONNX session: %w", createErr)
	}

	return &ONNXEngine{
		session: session,
	}, nil
}

// Synthesize runs the ONNX model to generate audio.
// tokens: 1D array of token IDs (will be wrapped with pad token 0 at start and end)
// style: 1D array of voice style
// speed: float32 multiplier
func (e *ONNXEngine) Synthesize(tokens []int64, style api.VoiceProfile, speed float32) ([]float32, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Determine expected style length and extract the correct slice.
	// Style is indexed by the unpadded token count, matching the Python reference:
	//   voice = voice[len(tokens)]  (before padding)
	var styleSlice []float32
	if len(style) == kokoroStyleDim {
		styleSlice = []float32(style)
	} else if len(style) > kokoroStyleDim {
		// Style is a sequence of kokoroStyleDim-dim vectors indexed by unpadded token count.
		idx := len(tokens)
		numStyles := len(style) / kokoroStyleDim
		if idx >= numStyles {
			idx = numStyles - 1
		}
		offset := idx * kokoroStyleDim
		styleSlice = []float32(style)[offset : offset+kokoroStyleDim]
	} else {
		return nil, fmt.Errorf("invalid style vector length: %d (expected %d or multiple)", len(style), kokoroStyleDim)
	}

	// Wrap tokens with pad token 0 at start and end, exactly as the Python
	// reference does: tokens = [[0, *tokens, 0]]
	// The leading 0 signals start-of-utterance and the trailing 0 signals
	// end-of-utterance. Without the trailing 0 the model does not receive a
	// clean stop signal and generates a glottal artifact at the end.
	padded := make([]int64, 0, len(tokens)+2)
	padded = append(padded, 0)
	padded = append(padded, tokens...)
	padded = append(padded, 0)
	tokens = padded

	// Create Tensors
	tokensShape := ort.NewShape(1, int64(len(tokens)))
	tokensTensor, err := ort.NewTensor(tokensShape, tokens)
	if err != nil {
		return nil, fmt.Errorf("failed to create tokens tensor: %w", err)
	}
	defer tokensTensor.Destroy()

	styleShape := ort.NewShape(1, int64(kokoroStyleDim))
	styleTensor, err := ort.NewTensor(styleShape, styleSlice)
	if err != nil {
		return nil, fmt.Errorf("failed to create style tensor: %w", err)
	}
	defer styleTensor.Destroy()

	speedShape := ort.NewShape(1)
	speedTensor, err := ort.NewTensor(speedShape, []float32{speed})
	if err != nil {
		return nil, fmt.Errorf("failed to create speed tensor: %w", err)
	}
	defer speedTensor.Destroy()

	inputs := []ort.Value{tokensTensor, styleTensor, speedTensor}
	outputs := make([]ort.Value, 1) // We expect 1 output: audio
	
	err = e.session.Run(inputs, outputs)
	if err != nil {
		return nil, fmt.Errorf("ONNX inference failed: %w", err)
	}
	defer func() {
		for _, out := range outputs {
			if out != nil {
				out.Destroy()
			}
		}
	}()

	audioTensor, ok := outputs[0].(*ort.Tensor[float32])
	if !ok {
		return nil, fmt.Errorf("expected output to be float32 tensor, got %T", outputs[0])
	}

	// Clone the data so we can destroy the tensor
	audioData := audioTensor.GetData()
	result := make([]float32, len(audioData))
	copy(result, audioData)

	return result, nil
}

// Close cleans up the ONNX environment and session.
func (e *ONNXEngine) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.session != nil {
		e.session.Destroy()
		e.session = nil
		ort.DestroyEnvironment()
	}
}
