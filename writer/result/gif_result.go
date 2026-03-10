package result

import "github.com/brainplusplus/go-qr-code/matrix"

type GIFResult struct {
	baseResult
}

func NewGIF(m *matrix.Matrix, data []byte) *GIFResult {
	return &GIFResult{baseResult: newBaseResult(m, data, "image/gif")}
}
