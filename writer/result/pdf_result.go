package result

import "github.com/brainplusplus/go-qr-code/matrix"

type PDFResult struct {
	baseResult
}

func NewPDF(m *matrix.Matrix, data []byte) *PDFResult {
	return &PDFResult{baseResult: newBaseResult(m, data, "application/pdf")}
}
