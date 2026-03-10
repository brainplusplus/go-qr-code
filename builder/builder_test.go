package builder_test

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/builder"
	qrcolor "github.com/brainplusplus/go-qr-code/color"
	"github.com/brainplusplus/go-qr-code/encoding"
	"github.com/brainplusplus/go-qr-code/label"
	fontpkg "github.com/brainplusplus/go-qr-code/label/font"
	marginpkg "github.com/brainplusplus/go-qr-code/label/margin"
	"github.com/brainplusplus/go-qr-code/writer"
)

func TestBuilderMirrorsUpstreamPNGFlow(t *testing.T) {
	b := builder.New(
		builder.WithWriter(writer.NewPNGWriter()),
		builder.WithWriterOptions(map[string]any{}),
		builder.WithData("Custom QR code contents"),
		builder.WithEncoding(encoding.New("UTF-8")),
		builder.WithErrorCorrectionLevel(qrcode.ErrorCorrectionLevelHigh),
		builder.WithSize(300),
		builder.WithMargin(10),
		builder.WithRoundBlockSizeMode(qrcode.RoundBlockSizeModeMargin),
		builder.WithLabelText("This is the label"),
		builder.WithLabelAlignment(label.AlignmentCenter),
	)

	result, err := b.Build()
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}

	if got := result.MimeType(); got != "image/png" {
		t.Fatalf("unexpected mime type: %s", got)
	}
}

func TestBuilderCanOverrideDefaultsAtBuildTime(t *testing.T) {
	b := builder.New(
		builder.WithData("QR Code"),
	)

	result, err := b.Build(
		builder.WithSize(400),
		builder.WithMargin(15),
	)
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}

	img, err := png.Decode(bytes.NewReader(result.Bytes()))
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	if got := img.Bounds().Dx(); got != 430 {
		t.Fatalf("unexpected width: %d", got)
	}
	if got := img.Bounds().Dy(); got != 430 {
		t.Fatalf("unexpected height: %d", got)
	}
}

func TestBuilderCanValidateGeneratedResult(t *testing.T) {
	b := builder.New(
		builder.WithData("Validated QR Code"),
		builder.WithValidateResult(true),
	)

	result, err := b.Build()
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}

	if got := result.MimeType(); got != "image/png" {
		t.Fatalf("unexpected mime type: %s", got)
	}
}

func TestBuilderSupportsFluentPNGUsage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "company", "batch", "qrcode.png")

	result, err := builder.Create().
		Writer(writer.NewPNGWriter()).
		WriterOptions(map[string]any{}).
		Data("Custom QR code contents").
		Encoding(encoding.New("UTF-8")).
		ErrorCorrectionLevel(qrcode.ErrorCorrectionLevelHigh).
		Size(500).
		Margin(10).
		RoundBlockSizeMode(qrcode.RoundBlockSizeModeMargin).
		LabelText("batch-qr").
		LabelFont(fontpkg.NotoSans(36)).
		LabelAlignment(label.AlignmentCenter).
		ValidateResult(false).
		Build()
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}

	if err := result.SaveToFile(path); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}

	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	if got := img.Bounds().Dx(); got != 520 {
		t.Fatalf("unexpected width: %d", got)
	}
}

func TestBuilderSupportsFluentLogoAndColorConfiguration(t *testing.T) {
	result, err := builder.Create().
		ForegroundColor(qrcolor.New(1, 2, 3)).
		BackgroundColor(qrcolor.New(250, 251, 252)).
		LabelMargin(marginpkg.New(1, 2, 3, 4)).
		LabelTextColor(qrcolor.New(10, 20, 30)).
		LogoPath(filepath.Join("..", "writer", "testdata", "bender.png")).
		LogoResizeToWidth(40).
		LogoResizeToHeight(40).
		LogoPunchoutBackground(true).
		LabelText("QR").
		Data("QR Code").
		Build()
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}
	if got := result.MimeType(); got != "image/png" {
		t.Fatalf("unexpected mime type: %q", got)
	}
}
