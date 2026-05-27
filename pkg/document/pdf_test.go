package document

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPDFParser_Parse(t *testing.T) {
	parser := NewPDFParser()

	// Using a dummy path to verify missing file handling
	// A robust test would construct a minimalist valid PDF file to test content extraction.
	tempDir, err := os.MkdirTemp("", "pdf_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	invalidPath := filepath.Join(tempDir, "missing.pdf")

	chapters, err := parser.Parse(invalidPath)
	if err == nil {
		t.Error("expected error for missing file, got nil")
	}
	if len(chapters) != 0 {
		t.Errorf("expected 0 chapters for missing file, got %d", len(chapters))
	}
}
