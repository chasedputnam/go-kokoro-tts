package document

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestEPUBParser_Parse(t *testing.T) {
	parser := NewEPUBParser()

	tempDir, err := os.MkdirTemp("", "epub_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Test missing file
	invalidPath := filepath.Join(tempDir, "missing.epub")
	_, err = parser.Parse(invalidPath)
	if err == nil {
		t.Error("expected error for missing file, got nil")
	}

	// Test valid minimal EPUB structure
	validPath := filepath.Join(tempDir, "valid.epub")
	f, err := os.Create(validPath)
	if err != nil {
		t.Fatalf("failed to create valid epub file: %v", err)
	}
	w := zip.NewWriter(f)
	
	// Write a mock HTML chapter
	fWriter, err := w.Create("chapter1.html")
	if err != nil {
		t.Fatalf("failed to create chapter1.html in zip: %v", err)
	}
	fWriter.Write([]byte("<html><body><p>This is a test chapter.</p></body></html>"))
	w.Close()
	f.Close()

	chapters, err := parser.Parse(validPath)
	if err != nil {
		t.Errorf("expected no error for valid EPUB, got: %v", err)
	}
	if len(chapters) != 1 {
		t.Errorf("expected 1 chapter, got %d", len(chapters))
	} else if chapters[0].Text != "This is a test chapter." {
		t.Errorf("extracted text mismatch: %q", chapters[0].Text)
	}
}
