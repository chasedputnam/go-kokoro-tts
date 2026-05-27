package document

// Chapter represents a section of a document.
// For PDFs, this might just be a page or the whole document.
// For EPUBs, it aligns with actual chapters.
type Chapter struct {
	Title string
	Text  string
}

// Parser defines the interface for extracting text from document files.
type Parser interface {
	Parse(filepath string) ([]Chapter, error)
}
