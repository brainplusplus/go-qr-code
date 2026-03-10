package writer_test

import (
	"strings"
	"testing"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/writer"
)

func TestConsoleWriterRendersTextOutput(t *testing.T) {
	result, err := writer.NewConsoleWriter().Write(qrcode.New("QR Code"), nil, nil, nil)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if got := result.MimeType(); got != "text/plain; charset=utf-8" {
		t.Fatalf("unexpected mime type: %q", got)
	}
	if !strings.Contains(result.String(), "██") {
		t.Fatalf("expected block characters, got %q", result.String())
	}
	if got, want := strings.Count(strings.TrimSuffix(result.String(), "\n"), "\n")+1, result.Matrix().BlockCount(); got != want {
		t.Fatalf("unexpected line count: got %d want %d", got, want)
	}
}
