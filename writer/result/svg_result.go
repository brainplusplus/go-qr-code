package result

import "github.com/brainplusplus/go-qr-code/matrix"

type SVGResult struct {
	baseResult
}

func NewSVG(m *matrix.Matrix, data []byte) *SVGResult {
	return &SVGResult{baseResult: newBaseResult(m, data, "image/svg+xml")}
}
