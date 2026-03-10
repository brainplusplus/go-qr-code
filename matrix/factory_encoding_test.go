package matrix_test

import (
	"testing"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/encoding"
	"github.com/brainplusplus/go-qr-code/matrix"
)

func TestFactorySupportsISO88591Encoding(t *testing.T) {
	qr := qrcode.New("Héllo", qrcode.WithEncoding(encoding.New("ISO-8859-1")))

	m, err := matrix.NewFactory().Create(qr)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if m == nil {
		t.Fatal("expected matrix")
	}
}
