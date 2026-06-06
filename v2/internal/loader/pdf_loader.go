package loader

import (
	"bytes"
	"fmt"
	"io"
	"log"

	"github.com/dslipak/pdf"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	pdfmodel "github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// LoadPDFFromReader extracts text from a PDF file provided as an io.ReaderAt.
func LoadPDFFromReader(ra io.ReaderAt, size int64) (string, error) {
	log.Printf("DEBUG: LoadPDFFromReader called with size: %d", size)

	// Step 1: Decrypt using pdfcpu (handles AES-256)
	// pdfcpu needs a ReadSeeker
	rs := io.NewSectionReader(ra, 0, size)

	decryptedBuffer := &bytes.Buffer{}

	log.Println("DEBUG: Attempting decryption and optimization with pdfcpu...")

	// Create a default configuration (handles empty passwords)
	conf := pdfmodel.NewDefaultConfiguration()
	// ValidationRelaxed helps with some "malformed" structures
	conf.ValidationMode = pdfmodel.ValidationRelaxed

	// Try to optimize (this also decrypts if config has passwords)
	err := api.Optimize(rs, decryptedBuffer, conf)
	if err != nil {
		log.Printf("DEBUG: pdfcpu Optimize/Decrypt failed. Error: %v", err)
		// Fallback: If decryption fails (maybe it wasn't encrypted?), try reading it directly
		log.Println("DEBUG: Falling back to direct read...")
		decryptedBuffer = &bytes.Buffer{}
		_, errCopy := io.Copy(decryptedBuffer, io.NewSectionReader(ra, 0, size))
		if errCopy != nil {
			return "", fmt.Errorf("decryption failed and fallback copy failed: %w", errCopy)
		}
	} else {
		log.Printf("DEBUG: pdfcpu Optimize/Decryption successful. Buffer size: %d bytes", decryptedBuffer.Len())
	}

	// Step 2: Extract text using dslipak/pdf from the decrypted buffer
	decryptedBytes := decryptedBuffer.Bytes()
	decryptedReaderAt := bytes.NewReader(decryptedBytes)

	// Optional: Try to use pdfcpu to count pages in the decrypted buffer as extra check
	pdfcpuPageCount, err := api.PageCount(bytes.NewReader(decryptedBytes), nil)
	if err != nil {
		log.Printf("DEBUG: pdfcpu failed to count pages in decrypted buffer: %v", err)
	} else {
		log.Printf("DEBUG: pdfcpu sees %d pages in decrypted buffer.", pdfcpuPageCount)
	}

	reader, err := pdf.NewReader(decryptedReaderAt, int64(len(decryptedBytes)))
	if err != nil {
		log.Printf("DEBUG: dslipak/pdf Reader creation failed. Error: %v", err)
		return "", fmt.Errorf("failed to create PDF reader: %w", err)
	}

	var content bytes.Buffer
	totalPage := reader.NumPage()
	log.Printf("DEBUG: PDF opened by extractor. Total pages: %d", totalPage)

	for pageIndex := 1; pageIndex <= totalPage; pageIndex++ {
		p := reader.Page(pageIndex)
		if p.V.IsNull() {
			log.Printf("DEBUG: Page %d is null, skipping.", pageIndex)
			continue
		}

		text, err := p.GetPlainText(nil)
		if err != nil {
			log.Printf("DEBUG: Failed to get plain text for page %d. Error: %v", pageIndex, err)
			continue
		}
		log.Printf("DEBUG: Successfully extracted %d chars from page %d.", len(text), pageIndex)
		content.WriteString(text)
		content.WriteString("\n")
	}

	return content.String(), nil
}
