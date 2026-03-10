package writer_test

import (
	"path/filepath"
	"strings"
	"testing"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/logo"
	"github.com/brainplusplus/go-qr-code/writer"
)

func TestSVGWriterAcceptsSVGLogoWithExplicitDimensions(t *testing.T) {
	qr := qrcode.New("QR Code")
	qrLogo := logo.New(filepath.Join("testdata", "logo.svg"), logo.WithResizeToWidth(40), logo.WithResizeToHeight(40))

	result, err := writer.NewSVGWriter().Write(qr, qrLogo, nil, nil)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if got := result.MimeType(); got != "image/svg+xml" {
		t.Fatalf("unexpected mime type: %q", got)
	}
	if got := result.String(); !strings.Contains(got, "data:image/svg+xml;base64,") {
		t.Fatalf("expected embedded svg logo, got %q", got)
	}
}

func TestSVGWriterRejectsPunchoutBackgroundForSVGLogo(t *testing.T) {
	qr := qrcode.New("QR Code")
	qrLogo := logo.New(
		filepath.Join("testdata", "logo.svg"),
		logo.WithResizeToWidth(40),
		logo.WithResizeToHeight(40),
		logo.WithPunchoutBackground(true),
	)

	_, err := writer.NewSVGWriter().Write(qr, qrLogo, nil, nil)
	if err != writer.ErrSVGLogoPunchoutBackground {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRasterWriterRejectsSVGLogo(t *testing.T) {
	qr := qrcode.New("QR Code")
	qrLogo := logo.New(filepath.Join("testdata", "logo.svg"), logo.WithResizeToWidth(40), logo.WithResizeToHeight(40))

	_, err := writer.NewPNGWriter().Write(qr, qrLogo, nil, nil)
	if err != writer.ErrSVGLogoNotSupported {
		t.Fatalf("unexpected error: %v", err)
	}
}
