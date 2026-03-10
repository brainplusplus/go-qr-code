package result

import (
	"encoding/base64"
	"os"
	"path/filepath"

	"github.com/brainplusplus/go-qr-code/matrix"
)

type Result interface {
	Matrix() *matrix.Matrix
	Bytes() []byte
	String() string
	DataURI() string
	SaveToFile(path string) error
	MimeType() string
}

type baseResult struct {
	matrix   *matrix.Matrix
	bytes    []byte
	mimeType string
}

func newBaseResult(matrix *matrix.Matrix, data []byte, mimeType string) baseResult {
	return baseResult{matrix: matrix, bytes: data, mimeType: mimeType}
}

func (r *baseResult) Matrix() *matrix.Matrix {
	return r.matrix
}

func (r *baseResult) Bytes() []byte {
	return r.bytes
}

func (r *baseResult) String() string {
	return string(r.bytes)
}

func (r *baseResult) DataURI() string {
	return "data:" + r.mimeType + ";base64," + base64.StdEncoding.EncodeToString(r.bytes)
}

func (r *baseResult) MimeType() string {
	return r.mimeType
}

func (r *baseResult) SaveToFile(path string) error {
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}

	return os.WriteFile(path, r.bytes, 0o644)
}

type PNGResult struct {
	baseResult
}

func NewPNG(matrix *matrix.Matrix, data []byte) *PNGResult {
	return &PNGResult{baseResult: newBaseResult(matrix, data, "image/png")}
}
