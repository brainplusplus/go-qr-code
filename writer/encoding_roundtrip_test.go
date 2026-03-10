package writer_test

import (
	"bytes"
	"image"
	"testing"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/encoding"
	"github.com/brainplusplus/go-qr-code/writer"
	"github.com/makiuchi-d/gozxing"
	makiuchiqrcode "github.com/makiuchi-d/gozxing/qrcode"
)

func TestPNGWriterRoundTripsISO88591Data(t *testing.T) {
	qr := qrcode.New("Héllo", qrcode.WithEncoding(encoding.New("ISO-8859-1")))

	result, err := writer.NewPNGWriter().Write(qr, nil, nil, nil)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if err := writer.NewPNGWriter().ValidateResult(result, qr.Data()); err != nil {
		t.Fatalf("validate failed: %v", err)
	}
}

func TestPNGWriterEncodesISO88591ByteSegmentsAndECI(t *testing.T) {
	qr := qrcode.New("Olá", qrcode.WithEncoding(encoding.New("ISO-8859-1")))

	result, err := writer.NewPNGWriter().Write(qr, nil, nil, nil)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}

	decoded := decodePNGResult(t, result.Bytes())
	segments, ok := decoded.GetResultMetadata()[gozxing.ResultMetadataType_BYTE_SEGMENTS].([][]byte)
	if !ok || len(segments) == 0 {
		t.Fatalf("expected byte segments, got %T", decoded.GetResultMetadata()[gozxing.ResultMetadataType_BYTE_SEGMENTS])
	}
	if want := []byte{'O', 'l', 0xE1}; !bytes.Equal(segments[0], want) {
		t.Fatalf("unexpected byte segment: got %v want %v", segments[0], want)
	}
	if got, _ := decoded.GetResultMetadata()[gozxing.ResultMetadataType_SYMBOLOGY_IDENTIFIER].(string); got != "]Q2" {
		t.Fatalf("unexpected symbology identifier: %q", got)
	}
}

func decodePNGResult(t *testing.T, payload []byte) *gozxing.Result {
	t.Helper()

	img, _, err := image.Decode(bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("decode png payload: %v", err)
	}

	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		t.Fatalf("prepare png payload: %v", err)
	}

	decoded, err := makiuchiqrcode.NewQRCodeReader().Decode(bmp, nil)
	if err != nil {
		t.Fatalf("decode qr payload: %v", err)
	}

	return decoded
}
