package writer_test

import (
	"bytes"
	"testing"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/writer"
)

func TestBinaryWriterSerializesMatrixDeterministically(t *testing.T) {
	qr := qrcode.New("QR Code")
	w := writer.NewBinaryWriter()

	first, err := w.Write(qr, nil, nil, nil)
	if err != nil {
		t.Fatalf("first write failed: %v", err)
	}
	second, err := w.Write(qr, nil, nil, nil)
	if err != nil {
		t.Fatalf("second write failed: %v", err)
	}
	if got, want := len(first.Bytes()), first.Matrix().BlockCount()*first.Matrix().BlockCount(); got != want {
		t.Fatalf("unexpected byte length: got %d want %d", got, want)
	}
	if !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Fatal("binary serialization is not deterministic")
	}
}
