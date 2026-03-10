package writer

import (
	"bytes"
	"fmt"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/label"
	"github.com/brainplusplus/go-qr-code/logo"
	"github.com/brainplusplus/go-qr-code/writer/result"
)

type EPSWriter struct{}

func NewEPSWriter() *EPSWriter {
	return &EPSWriter{}
}

func (w *EPSWriter) Write(qrCode *qrcode.QRCode, qrLogo *logo.Logo, qrLabel *label.Label, options map[string]any) (result.Result, error) {
	_ = qrLogo
	_ = qrLabel
	_ = options

	m, err := matrixFactoryCreate(qrCode)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	buf.WriteString("%!PS-Adobe-3.0 EPSF-3.0\n")
	buf.WriteString(fmt.Sprintf("%%%%BoundingBox: 0 0 %d %d\n", m.OuterSize(), m.OuterSize()))
	buf.WriteString("1 setlinejoin\n")
	bg := qrCode.BackgroundColor()
	buf.WriteString(fmt.Sprintf("%.4f %.4f %.4f setrgbcolor\n", float64(bg.Red())/255.0, float64(bg.Green())/255.0, float64(bg.Blue())/255.0))
	buf.WriteString(fmt.Sprintf("0 0 %d %d rectfill\n", m.OuterSize(), m.OuterSize()))
	fg := qrCode.ForegroundColor()
	buf.WriteString(fmt.Sprintf("%.4f %.4f %.4f setrgbcolor\n", float64(fg.Red())/255.0, float64(fg.Green())/255.0, float64(fg.Blue())/255.0))

	blockSize := m.BlockSize()
	for y := 0; y < m.BlockCount(); y++ {
		for x := 0; x < m.BlockCount(); x++ {
			if !m.BlockValue(y, x) {
				continue
			}
			px := float64(m.MarginLeft()) + float64(x)*blockSize
			py := float64(m.OuterSize()) - float64(m.MarginLeft()) - float64(y+1)*blockSize
			buf.WriteString(fmt.Sprintf("%.4f %.4f %.4f %.4f rectfill\n", px, py, blockSize, blockSize))
		}
	}
	buf.WriteString("showpage\n")

	return result.NewEPS(m, buf.Bytes()), nil
}
