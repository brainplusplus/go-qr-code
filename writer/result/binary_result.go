package result

import "github.com/brainplusplus/go-qr-code/matrix"

type BinaryResult struct {
	baseResult
}

func NewBinary(m *matrix.Matrix, data []byte) *BinaryResult {
	return &BinaryResult{baseResult: newBaseResult(m, data, "application/octet-stream")}
}
