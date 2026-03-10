package writer_test

import (
	"bytes"
	"testing"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/writer"
)

func TestPDFWriterProducesPDFPayload(t *testing.T) {
	result, err := writer.NewPDFWriter().Write(qrcode.New("QR Code"), nil, nil, nil)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if got := result.MimeType(); got != "application/pdf" {
		t.Fatalf("unexpected mime type: %q", got)
	}
	if !bytes.HasPrefix(result.Bytes(), []byte("%PDF-")) {
		t.Fatalf("unexpected pdf header: %q", result.Bytes())
	}
}
