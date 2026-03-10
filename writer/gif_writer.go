package writer

import (
	"bytes"
	"fmt"
	"image/gif"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/label"
	"github.com/brainplusplus/go-qr-code/logo"
	"github.com/brainplusplus/go-qr-code/writer/result"
)

type GIFWriter struct{}

func NewGIFWriter() *GIFWriter {
	return &GIFWriter{}
}

func (w *GIFWriter) Write(qrCode *qrcode.QRCode, qrLogo *logo.Logo, qrLabel *label.Label, options map[string]any) (result.Result, error) {
	raster, err := renderRaster(qrCode, qrLogo, qrLabel)
	if err != nil {
		return nil, err
	}

	buf := bytes.NewBuffer(nil)
	if err := gif.Encode(buf, applyColorPalette(raster.image, options), nil); err != nil {
		return nil, fmt.Errorf("encode gif: %w", err)
	}

	return result.NewGIF(raster.matrix, buf.Bytes()), nil
}
