package writer_test

import (
	"path/filepath"
	"testing"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/matrix"
	"github.com/brainplusplus/go-qr-code/writer/result"
)

func TestTextAndVectorResultsExposeMimeTypesAndBytes(t *testing.T) {
	m, err := matrix.New([][]bool{{true, false}, {false, true}}, 20, 2, qrcode.RoundBlockSizeModeMargin)
	if err != nil {
		t.Fatalf("create matrix: %v", err)
	}

	tests := []struct {
		name string
		got  result.Result
		mime string
		data string
	}{
		{name: "svg", got: result.NewSVG(m, []byte("<svg/>")), mime: "image/svg+xml", data: "<svg/>"},
		{name: "gif", got: result.NewGIF(m, []byte("GIF89a")), mime: "image/gif", data: "GIF89a"},
		{name: "webp", got: result.NewWebP(m, []byte("RIFF")), mime: "image/webp", data: "RIFF"},
		{name: "pdf", got: result.NewPDF(m, []byte("%PDF-1.7")), mime: "application/pdf", data: "%PDF-1.7"},
		{name: "eps", got: result.NewEPS(m, []byte("%!PS-Adobe-3.0 EPSF-3.0")), mime: "application/postscript", data: "%!PS-Adobe-3.0 EPSF-3.0"},
		{name: "binary", got: result.NewBinary(m, []byte{0x01, 0x00, 0x01}), mime: "application/octet-stream", data: string([]byte{0x01, 0x00, 0x01})},
		{name: "console", got: result.NewConsole(m, []byte("██\n██\n")), mime: "text/plain; charset=utf-8", data: "██\n██\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.got.MimeType(); got != tt.mime {
				t.Fatalf("unexpected mime type: got %q want %q", got, tt.mime)
			}
			if got := tt.got.String(); got != tt.data {
				t.Fatalf("unexpected string data: got %q want %q", got, tt.data)
			}
			if got := tt.got.Matrix(); got != m {
				t.Fatalf("unexpected matrix pointer: %p", got)
			}
		})
	}
}

func TestSharedResultsSaveToNestedPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "outputs", "qr.txt")

	if err := result.NewConsole(nil, []byte("##\n##\n")).SaveToFile(path); err != nil {
		t.Fatalf("save failed: %v", err)
	}
}
