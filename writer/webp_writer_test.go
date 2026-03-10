package writer_test

import (
	"bytes"
	"testing"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/writer"
	imgwebp "golang.org/x/image/webp"
)

func TestWebPWriterProducesValidWebP(t *testing.T) {
	result, err := writer.NewWebPWriter().Write(qrcode.New("QR Code"), nil, nil, nil)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if got := result.MimeType(); got != "image/webp" {
		t.Fatalf("unexpected mime type: %q", got)
	}
	if _, err := imgwebp.Decode(bytes.NewReader(result.Bytes())); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
}
