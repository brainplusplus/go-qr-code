package writer_test

import (
	"bytes"
	"image/gif"
	"testing"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/writer"
)

func TestGIFWriterProducesValidGIF(t *testing.T) {
	result, err := writer.NewGIFWriter().Write(qrcode.New("QR Code"), nil, nil, nil)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if got := result.MimeType(); got != "image/gif" {
		t.Fatalf("unexpected mime type: %q", got)
	}
	if _, err := gif.Decode(bytes.NewReader(result.Bytes())); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
}
