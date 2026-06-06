package loader

import (
	"bytes"
	"fmt"
	"io"

	"github.com/ledongthuc/pdf"
)

// LoadPDFFromReader extracts text from a PDF file provided as an io.ReaderAt.
func LoadPDFFromReader(ra io.ReaderAt, size int64) (string, error) {
	reader, err := pdf.NewReader(ra, size)
	if err != nil {
		return "", fmt.Errorf("failed to create PDF reader: %w", err)
	}

	var content bytes.Buffer
	totalPage := reader.NumPage()

	for pageIndex := 1; pageIndex <= totalPage; pageIndex++ {
		p := reader.Page(pageIndex)
		if p.V.IsNull() {
			continue
		}

		text, err := p.GetPlainText(nil)
		if err != nil {
			// Log error but continue to next page?
            // For now, let's just append what we can or return error if critical.
            // Choosing to continue for robustness.
			continue
		}
		content.WriteString(text)
        content.WriteString("\n") // Add newline between pages
	}

	return content.String(), nil
}
