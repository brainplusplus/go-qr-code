package result

import "github.com/brainplusplus/go-qr-code/matrix"

type EPSResult struct {
	baseResult
}

func NewEPS(m *matrix.Matrix, data []byte) *EPSResult {
	return &EPSResult{baseResult: newBaseResult(m, data, "application/postscript")}
}
