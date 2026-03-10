package writer_test

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/encoding"
	"github.com/brainplusplus/go-qr-code/label"
	"github.com/brainplusplus/go-qr-code/logo"
	"github.com/brainplusplus/go-qr-code/writer"
)

func TestPNGWriterProducesUsablePNGResult(t *testing.T) {
	qr := qrcode.New("QR Code")
	w := writer.NewPNGWriter()

	result, err := w.Write(qr, nil, nil, nil)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}

	if got := result.MimeType(); got != "image/png" {
		t.Fatalf("unexpected mime type: %s", got)
	}
	if got := result.DataURI(); !strings.HasPrefix(got, "data:image/png;base64,") {
		t.Fatalf("unexpected data uri: %s", got)
	}

	img, err := png.Decode(bytes.NewReader(result.Bytes()))
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	if got := img.Bounds().Dx(); got != 320 {
		t.Fatalf("unexpected width: %d", got)
	}
	if got := img.Bounds().Dy(); got != 320 {
		t.Fatalf("unexpected height: %d", got)
	}
}

func TestPNGWriterCanValidateGeneratedResult(t *testing.T) {
	qr := qrcode.New("Life is too short to be generating QR codes")
	w := writer.NewPNGWriter()

	result, err := w.Write(qr, nil, nil, nil)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}

	if err := w.ValidateResult(result, qr.Data()); err != nil {
		t.Fatalf("validate failed: %v", err)
	}
}

func TestPNGResultCanBeSavedToFile(t *testing.T) {
	qr := qrcode.New("QR Code")
	w := writer.NewPNGWriter()

	result, err := w.Write(qr, nil, nil, nil)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}

	path := filepath.Join(t.TempDir(), "qrcode.png")
	if err := result.SaveToFile(path); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		t.Fatalf("decode saved file failed: %v", err)
	}
}

func TestPNGResultCreatesParentDirectoriesWhenSaving(t *testing.T) {
	qr := qrcode.New("QR Code")
	w := writer.NewPNGWriter()

	result, err := w.Write(qr, nil, nil, nil)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}

	path := filepath.Join(t.TempDir(), "company", "batch", "qrcode.png")
	if err := result.SaveToFile(path); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		t.Fatalf("decode saved file failed: %v", err)
	}
}

func TestPNGWriterRejectsInvalidEncoding(t *testing.T) {
	qr := qrcode.New(
		"Spëcial",
		qrcode.WithEncoding(encoding.New("x-imaginary-charset")),
	)

	_, err := writer.NewPNGWriter().Write(qr, nil, nil, nil)
	if err == nil {
		t.Fatal("expected unsupported encoding error")
	}
	if !strings.Contains(err.Error(), "unsupported encoding") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPNGWriterSupportsNumberOfColorsOption(t *testing.T) {
	qr := qrcode.New("QR Code")
	w := writer.NewPNGWriter()

	result, err := w.Write(qr, nil, nil, map[string]any{writer.WRITER_OPTION_NUMBER_OF_COLORS: 2})
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}

	img, err := png.Decode(bytes.NewReader(result.Bytes()))
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	if _, ok := img.(*image.Paletted); !ok {
		t.Fatalf("expected paletted image, got %T", img)
	}
}

func TestPNGWriterRejectsLabelLineBreaks(t *testing.T) {
	qr := qrcode.New("QR Code")
	qrLabel := label.New("this\none has\nline breaks")

	_, err := writer.NewPNGWriter().Write(qr, nil, qrLabel, nil)
	if err == nil {
		t.Fatal("expected label line break error")
	}
	if err != writer.ErrLabelLineBreaks {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPNGWriterAppliesRasterLogoOverlay(t *testing.T) {
	qr := qrcode.New("QR Code")
	qrLogo := logo.New(filepath.Join("testdata", "bender.png"), logo.WithResizeToWidth(40), logo.WithPunchoutBackground(true))
	w := writer.NewPNGWriter()

	result, err := w.Write(qr, qrLogo, nil, nil)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}

	if err := w.ValidateResult(result, qr.Data()); err != nil {
		t.Fatalf("validate failed: %v", err)
	}
}
