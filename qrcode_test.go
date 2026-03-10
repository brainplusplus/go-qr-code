package qrcode_test

import (
	"testing"

	qrcode "github.com/brainplusplus/go-qr-code"
	qrcolor "github.com/brainplusplus/go-qr-code/color"
	"github.com/brainplusplus/go-qr-code/encoding"
)

func TestQRCodeDefaultsMatchUpstreamBaseline(t *testing.T) {
	qr := qrcode.New("Data")

	if got := qr.Data(); got != "Data" {
		t.Fatalf("unexpected data: %q", got)
	}
	if got := qr.Encoding().String(); got != "UTF-8" {
		t.Fatalf("unexpected encoding: %q", got)
	}
	if got := qr.ErrorCorrectionLevel(); got != qrcode.ErrorCorrectionLevelLow {
		t.Fatalf("unexpected error correction level: %q", got)
	}
	if got := qr.Size(); got != 300 {
		t.Fatalf("unexpected size: %d", got)
	}
	if got := qr.Margin(); got != 10 {
		t.Fatalf("unexpected margin: %d", got)
	}
	if got := qr.RoundBlockSizeMode(); got != qrcode.RoundBlockSizeModeMargin {
		t.Fatalf("unexpected round block size mode: %q", got)
	}
	if got := qr.ForegroundColor().Hex(); got != "#000000" {
		t.Fatalf("unexpected foreground color: %s", got)
	}
	if got := qr.BackgroundColor().Hex(); got != "#ffffff" {
		t.Fatalf("unexpected background color: %s", got)
	}
}

func TestQRCodeOptionsOverrideDefaults(t *testing.T) {
	qr := qrcode.New(
		"Data",
		qrcode.WithEncoding(encoding.New("ISO-8859-1")),
		qrcode.WithErrorCorrectionLevel(qrcode.ErrorCorrectionLevelHigh),
		qrcode.WithSize(400),
		qrcode.WithMargin(15),
		qrcode.WithRoundBlockSizeMode(qrcode.RoundBlockSizeModeShrink),
		qrcode.WithForegroundColor(qrcolor.New(1, 2, 3)),
		qrcode.WithBackgroundColor(qrcolor.New(250, 251, 252)),
	)

	if got := qr.Encoding().String(); got != "ISO-8859-1" {
		t.Fatalf("unexpected encoding: %q", got)
	}
	if got := qr.ErrorCorrectionLevel(); got != qrcode.ErrorCorrectionLevelHigh {
		t.Fatalf("unexpected error correction level: %q", got)
	}
	if got := qr.Size(); got != 400 {
		t.Fatalf("unexpected size: %d", got)
	}
	if got := qr.Margin(); got != 15 {
		t.Fatalf("unexpected margin: %d", got)
	}
	if got := qr.RoundBlockSizeMode(); got != qrcode.RoundBlockSizeModeShrink {
		t.Fatalf("unexpected round block size mode: %q", got)
	}
	if got := qr.ForegroundColor().Hex(); got != "#010203" {
		t.Fatalf("unexpected foreground color: %s", got)
	}
	if got := qr.BackgroundColor().Hex(); got != "#fafbfc" {
		t.Fatalf("unexpected background color: %s", got)
	}
}

func TestQRCodeNormalizesEncodingMetadata(t *testing.T) {
	qr := qrcode.New("Data", qrcode.WithEncoding(encoding.New("iso8859_1")))

	if got := qr.Encoding().String(); got != "ISO-8859-1" {
		t.Fatalf("unexpected encoding: %q", got)
	}
}
