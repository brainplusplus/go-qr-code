package writer

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/label"
	"github.com/brainplusplus/go-qr-code/logo"
	"github.com/brainplusplus/go-qr-code/matrix"
	"github.com/brainplusplus/go-qr-code/writer/result"
)

type SVGWriter struct{}

func NewSVGWriter() *SVGWriter {
	return &SVGWriter{}
}

func (w *SVGWriter) Write(qrCode *qrcode.QRCode, qrLogo *logo.Logo, qrLabel *label.Label, options map[string]any) (result.Result, error) {
	_ = options

	if qrLabel != nil && strings.Contains(qrLabel.Text(), "\n") {
		return nil, ErrLabelLineBreaks
	}

	m, err := matrixFactoryCreate(qrCode)
	if err != nil {
		return nil, err
	}

	labelHeight := 0
	if qrLabel != nil {
		labelHeight = qrLabel.Margin().Top() + int(qrLabel.Font().Size()) + qrLabel.Margin().Bottom()
	}
	canvasHeight := m.OuterSize() + labelHeight

	var buf bytes.Buffer
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	buf.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" xmlns:xlink=\"http://www.w3.org/1999/xlink\" width=\"")
	buf.WriteString(svgNumber(float64(m.OuterSize())))
	buf.WriteString("\" height=\"")
	buf.WriteString(svgNumber(float64(canvasHeight)))
	buf.WriteString("\" viewBox=\"0 0 ")
	buf.WriteString(svgNumber(float64(m.OuterSize())))
	buf.WriteByte(' ')
	buf.WriteString(svgNumber(float64(canvasHeight)))
	buf.WriteString("\">")
	buf.WriteString(`<rect width="100%" height="100%" fill="` + qrCode.BackgroundColor().Hex() + `"/>`)

	blockSize := m.BlockSize()
	for y := 0; y < m.BlockCount(); y++ {
		for x := 0; x < m.BlockCount(); x++ {
			if !m.BlockValue(y, x) {
				continue
			}
			buf.WriteString(`<rect x="`)
			buf.WriteString(svgNumber(float64(m.MarginLeft()) + float64(x)*blockSize))
			buf.WriteString(`" y="`)
			buf.WriteString(svgNumber(float64(m.MarginLeft()) + float64(y)*blockSize))
			buf.WriteString(`" width="`)
			buf.WriteString(svgNumber(blockSize))
			buf.WriteString(`" height="`)
			buf.WriteString(svgNumber(blockSize))
			buf.WriteString(`" fill="`)
			buf.WriteString(qrCode.ForegroundColor().Hex())
			buf.WriteString(`"/>`)
		}
	}

	if qrLogo != nil {
		markup, err := svgLogoMarkup(qrCode, m.OuterSize(), qrLogo)
		if err != nil {
			return nil, err
		}
		buf.WriteString(markup)
	}

	if qrLabel != nil {
		buf.WriteString(`<text x="50%" y="`)
		buf.WriteString(svgNumber(float64(m.OuterSize() + qrLabel.Margin().Top() + int(qrLabel.Font().Size()))))
		buf.WriteString(`" fill="`)
		buf.WriteString(qrLabel.TextColor().Hex())
		buf.WriteString(`" font-size="`)
		buf.WriteString(svgNumber(qrLabel.Font().Size()))
		buf.WriteString(`" font-family="sans-serif" text-anchor="middle">`)
		buf.WriteString(escapeXML(qrLabel.Text()))
		buf.WriteString(`</text>`)
	}

	buf.WriteString(`</svg>`)
	return result.NewSVG(m, buf.Bytes()), nil
}

func matrixFactoryCreate(qrCode *qrcode.QRCode) (*matrix.Matrix, error) {
	return matrix.NewFactory().Create(qrCode)
}

func svgLogoMarkup(qrCode *qrcode.QRCode, outerSize int, qrLogo *logo.Logo) (string, error) {
	if qrLogo.IsSVG() {
		if qrLogo.PunchoutBackground() {
			return "", ErrSVGLogoPunchoutBackground
		}
		if qrLogo.ResizeToWidth() == nil || qrLogo.ResizeToHeight() == nil {
			return "", ErrSVGLogoDimensions
		}
	}

	data, err := os.ReadFile(qrLogo.Path())
	if err != nil {
		return "", fmt.Errorf("read logo image: %w", err)
	}

	width, height, err := svgLogoDimensions(data, qrLogo)
	if err != nil {
		return "", err
	}

	x := outerSize/2 - width/2
	y := outerSize/2 - height/2
	var buf strings.Builder
	if qrLogo.PunchoutBackground() {
		buf.WriteString(`<rect x="`)
		buf.WriteString(svgNumber(float64(x)))
		buf.WriteString(`" y="`)
		buf.WriteString(svgNumber(float64(y)))
		buf.WriteString(`" width="`)
		buf.WriteString(svgNumber(float64(width)))
		buf.WriteString(`" height="`)
		buf.WriteString(svgNumber(float64(height)))
		buf.WriteString(`" fill="`)
		buf.WriteString(qrCode.BackgroundColor().Hex())
		buf.WriteString(`"/>`)
	}

	mimeType := "image/png"
	if qrLogo.IsSVG() {
		mimeType = "image/svg+xml"
	}

	buf.WriteString(`<image x="`)
	buf.WriteString(svgNumber(float64(x)))
	buf.WriteString(`" y="`)
	buf.WriteString(svgNumber(float64(y)))
	buf.WriteString(`" width="`)
	buf.WriteString(svgNumber(float64(width)))
	buf.WriteString(`" height="`)
	buf.WriteString(svgNumber(float64(height)))
	buf.WriteString(`" href="data:`)
	buf.WriteString(mimeType)
	buf.WriteString(`;base64,`)
	buf.WriteString(base64.StdEncoding.EncodeToString(data))
	buf.WriteString(`"/>`)

	return buf.String(), nil
}

func svgLogoDimensions(data []byte, qrLogo *logo.Logo) (int, int, error) {
	if qrLogo.ResizeToWidth() != nil && qrLogo.ResizeToHeight() != nil {
		return *qrLogo.ResizeToWidth(), *qrLogo.ResizeToHeight(), nil
	}

	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, 0, fmt.Errorf("decode logo image: %w", err)
	}

	width, height := logoSize(config.Width, config.Height, qrLogo)
	return width, height, nil
}

func svgNumber(value float64) string {
	text := fmt.Sprintf("%.4f", value)
	text = strings.TrimRight(text, "0")
	text = strings.TrimRight(text, ".")
	if text == "" {
		return "0"
	}
	return text
}

func escapeXML(value string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return replacer.Replace(value)
}
