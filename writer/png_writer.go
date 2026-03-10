package writer

import (
	"bytes"
	"fmt"
	"image"
	"image/color/palette"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	_ "image/png"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/label"
	"github.com/brainplusplus/go-qr-code/logo"
	"github.com/brainplusplus/go-qr-code/writer/result"
	"github.com/makiuchi-d/gozxing"
	makiuchiqrcode "github.com/makiuchi-d/gozxing/qrcode"
)

const (
	WRITER_OPTION_COMPRESSION_LEVEL = "compression_level"
	WRITER_OPTION_NUMBER_OF_COLORS  = "number_of_colors"
)

type PNGWriter struct{}

func NewPNGWriter() *PNGWriter {
	return &PNGWriter{}
}

func (w *PNGWriter) Write(qrCode *qrcode.QRCode, logoImage *logo.Logo, qrLabel *label.Label, options map[string]any) (result.Result, error) {
	raster, err := renderRaster(qrCode, logoImage, qrLabel)
	if err != nil {
		return nil, err
	}

	buf := bytes.NewBuffer(nil)
	encodedImage := applyColorPalette(raster.image, options)
	encoder := png.Encoder{CompressionLevel: compressionLevel(options)}
	if err := encoder.Encode(buf, encodedImage); err != nil {
		return nil, fmt.Errorf("encode png: %w", err)
	}

	return result.NewPNG(raster.matrix, buf.Bytes()), nil
}

func (w *PNGWriter) ValidateResult(res result.Result, expectedData string) error {
	img, _, err := image.Decode(bytes.NewReader(res.Bytes()))
	if err != nil {
		return fmt.Errorf("decode generated result: %w", err)
	}

	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return fmt.Errorf("prepare generated result for validation: %w", err)
	}

	decoded, err := makiuchiqrcode.NewQRCodeReader().Decode(bmp, nil)
	if err != nil {
		return fmt.Errorf("decode generated qr code: %w", err)
	}

	if decoded.GetText() != expectedData {
		return fmt.Errorf("unexpected validation data: got %q want %q", decoded.GetText(), expectedData)
	}

	return nil
}

func compressionLevel(options map[string]any) png.CompressionLevel {
	if options == nil {
		return png.DefaultCompression
	}

	value, ok := options[WRITER_OPTION_COMPRESSION_LEVEL]
	if !ok {
		return png.DefaultCompression
	}

	level, ok := value.(int)
	if !ok {
		return png.DefaultCompression
	}

	switch {
	case level < 0:
		return png.DefaultCompression
	case level == 0:
		return png.NoCompression
	case level <= 3:
		return png.BestSpeed
	case level >= 8:
		return png.BestCompression
	default:
		return png.DefaultCompression
	}
}

func applyColorPalette(img image.Image, options map[string]any) image.Image {
	if options == nil {
		return img
	}

	value, ok := options[WRITER_OPTION_NUMBER_OF_COLORS]
	if !ok {
		return img
	}

	numberOfColors, ok := value.(int)
	if !ok || numberOfColors <= 0 {
		return img
	}
	if numberOfColors > len(palette.Plan9) {
		numberOfColors = len(palette.Plan9)
	}

	paletted := image.NewPaletted(img.Bounds(), palette.Plan9[:numberOfColors])
	draw.FloydSteinberg.Draw(paletted, paletted.Rect, img, image.Point{})

	return paletted
}
