package document

import (
	"fmt"

	"github.com/ledongthuc/pdf"
)

// PDFParser implements the Parser interface for .pdf files.
type PDFParser struct{}

func NewPDFParser() *PDFParser {
	return &PDFParser{}
}

// Parse extracts text from a PDF file. It returns a single Chapter for the entire document,
// or one Chapter per page if desired. For simplicity, we return one Chapter per page here.
func (p *PDFParser) Parse(filepath string) ([]Chapter, error) {
	f, r, err := pdf.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open PDF: %w", err)
	}
	defer f.Close()

	var chapters []Chapter
	numPages := r.NumPage()

	for i := 1; i <= numPages; i++ {
		page := r.Page(i)
		if page.V.IsNull() {
			continue
		}
		
		content, err := page.GetPlainText(nil)
		if err != nil {
			continue // skip errors on specific pages
		}

		chapters = append(chapters, Chapter{
			Title: fmt.Sprintf("Page %d", i),
			Text:  content,
		})
	}

	return chapters, nil
}
