package result

import "github.com/brainplusplus/go-qr-code/matrix"

type WebPResult struct {
	baseResult
}

func NewWebP(m *matrix.Matrix, data []byte) *WebPResult {
	return &WebPResult{baseResult: newBaseResult(m, data, "image/webp")}
}
