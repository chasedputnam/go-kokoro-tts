package document

import (
	"archive/zip"
	"fmt"
	"io"
	"strings"

	"golang.org/x/net/html"
)

// EPUBParser implements the Parser interface for .epub files.
type EPUBParser struct{}

func NewEPUBParser() *EPUBParser {
	return &EPUBParser{}
}

// Parse extracts text from an EPUB file by reading its internal HTML/XHTML files.
func (p *EPUBParser) Parse(filepath string) ([]Chapter, error) {
	r, err := zip.OpenReader(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open EPUB as zip: %w", err)
	}
	defer r.Close()

	var chapters []Chapter

	for _, f := range r.File {
		// Very basic heuristic: look for HTML or XHTML files.
		// A robust parser would parse META-INF/container.xml, then the OPF to find the spine order.
		// For MVP parity, extracting text from all HTML files in zip order is usually close enough or at least functional.
		name := strings.ToLower(f.Name)
		if strings.HasSuffix(name, ".html") || strings.HasSuffix(name, ".xhtml") {
			rc, err := f.Open()
			if err != nil {
				continue
			}
			text, err := extractTextFromHTML(rc)
			rc.Close()

			if err == nil && strings.TrimSpace(text) != "" {
				chapters = append(chapters, Chapter{
					Title: f.Name,
					Text:  text,
				})
			}
		}
	}

	if len(chapters) == 0 {
		return nil, fmt.Errorf("no HTML/XHTML content found in EPUB")
	}

	return chapters, nil
}

func extractTextFromHTML(r io.Reader) (string, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	var extract func(*html.Node)
	extract = func(n *html.Node) {
		if n.Type == html.TextNode {
			data := strings.TrimSpace(n.Data)
			if data != "" {
				buf.WriteString(data)
				buf.WriteString(" ")
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			// Skip scripts and styles
			if c.Type == html.ElementNode && (c.Data == "script" || c.Data == "style") {
				continue
			}
			extract(c)
		}
	}

	extract(doc)
	return strings.TrimSpace(buf.String()), nil
}
