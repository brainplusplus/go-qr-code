package result

import "github.com/brainplusplus/go-qr-code/matrix"

type ConsoleResult struct {
	baseResult
}

func NewConsole(m *matrix.Matrix, data []byte) *ConsoleResult {
	return &ConsoleResult{baseResult: newBaseResult(m, data, "text/plain; charset=utf-8")}
}
