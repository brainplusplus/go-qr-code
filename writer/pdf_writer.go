package writer

import (
	"bytes"
	"fmt"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/label"
	"github.com/brainplusplus/go-qr-code/logo"
	"github.com/brainplusplus/go-qr-code/writer/result"
	"github.com/phpdave11/gofpdf"
)

type PDFWriter struct{}

func NewPDFWriter() *PDFWriter {
	return &PDFWriter{}
}

func (w *PDFWriter) Write(qrCode *qrcode.QRCode, qrLogo *logo.Logo, qrLabel *label.Label, options map[string]any) (result.Result, error) {
	_ = qrLogo
	_ = qrLabel
	_ = options

	m, err := matrixFactoryCreate(qrCode)
	if err != nil {
		return nil, err
	}

	pdf := gofpdf.NewCustom(&gofpdf.InitType{
		UnitStr: "pt",
		Size: gofpdf.SizeType{
			Wd: float64(m.OuterSize()),
			Ht: float64(m.OuterSize()),
		},
	})
	pdf.SetMargins(0, 0, 0)
	pdf.AddPage()
	bg := qrCode.BackgroundColor()
	pdf.SetFillColor(int(bg.Red()), int(bg.Green()), int(bg.Blue()))
	pdf.Rect(0, 0, float64(m.OuterSize()), float64(m.OuterSize()), "F")
	fg := qrCode.ForegroundColor()
	pdf.SetFillColor(int(fg.Red()), int(fg.Green()), int(fg.Blue()))

	blockSize := m.BlockSize()
	for y := 0; y < m.BlockCount(); y++ {
		for x := 0; x < m.BlockCount(); x++ {
			if !m.BlockValue(y, x) {
				continue
			}
			px := float64(m.MarginLeft()) + float64(x)*blockSize
			py := float64(m.MarginLeft()) + float64(y)*blockSize
			pdf.Rect(px, py, blockSize, blockSize, "F")
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("encode pdf: %w", err)
	}

	return result.NewPDF(m, buf.Bytes()), nil
}
