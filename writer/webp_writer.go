package writer

import (
	"bytes"
	"fmt"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/label"
	"github.com/brainplusplus/go-qr-code/logo"
	"github.com/brainplusplus/go-qr-code/writer/result"
	deepwebp "github.com/deepteams/webp"
)

type WebPWriter struct{}

func NewWebPWriter() *WebPWriter {
	return &WebPWriter{}
}

func (w *WebPWriter) Write(qrCode *qrcode.QRCode, qrLogo *logo.Logo, qrLabel *label.Label, options map[string]any) (result.Result, error) {
	_ = options

	raster, err := renderRaster(qrCode, qrLogo, qrLabel)
	if err != nil {
		return nil, err
	}

	buf := bytes.NewBuffer(nil)
	if err := deepwebp.Encode(buf, raster.image, &deepwebp.EncoderOptions{Lossless: true, Quality: 75}); err != nil {
		return nil, fmt.Errorf("encode webp: %w", err)
	}

	return result.NewWebP(raster.matrix, buf.Bytes()), nil
}
