package writer

import (
	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/label"
	"github.com/brainplusplus/go-qr-code/logo"
	"github.com/brainplusplus/go-qr-code/writer/result"
)

type BinaryWriter struct{}

func NewBinaryWriter() *BinaryWriter {
	return &BinaryWriter{}
}

func (w *BinaryWriter) Write(qrCode *qrcode.QRCode, qrLogo *logo.Logo, qrLabel *label.Label, options map[string]any) (result.Result, error) {
	_ = qrLogo
	_ = qrLabel
	_ = options

	m, err := matrixFactoryCreate(qrCode)
	if err != nil {
		return nil, err
	}

	data := make([]byte, 0, m.BlockCount()*m.BlockCount())
	for y := 0; y < m.BlockCount(); y++ {
		for x := 0; x < m.BlockCount(); x++ {
			if m.BlockValue(y, x) {
				data = append(data, 1)
			} else {
				data = append(data, 0)
			}
		}
	}

	return result.NewBinary(m, data), nil
}
