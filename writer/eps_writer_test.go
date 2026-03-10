package writer_test

import (
	"bytes"
	"testing"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/writer"
)

func TestEPSWriterProducesEPSPayload(t *testing.T) {
	result, err := writer.NewEPSWriter().Write(qrcode.New("QR Code"), nil, nil, nil)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if got := result.MimeType(); got != "application/postscript" {
		t.Fatalf("unexpected mime type: %q", got)
	}
	if !bytes.HasPrefix(result.Bytes(), []byte("%!PS-Adobe-3.0 EPSF-3.0")) {
		t.Fatalf("unexpected eps header: %q", result.Bytes())
	}
}
