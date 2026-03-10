package writer

import (
	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/label"
	"github.com/brainplusplus/go-qr-code/logo"
	"github.com/brainplusplus/go-qr-code/writer/result"
)

type ConsoleWriter struct{}

func NewConsoleWriter() *ConsoleWriter {
	return &ConsoleWriter{}
}

func (w *ConsoleWriter) Write(qrCode *qrcode.QRCode, qrLogo *logo.Logo, qrLabel *label.Label, options map[string]any) (result.Result, error) {
	_ = qrLogo
	_ = qrLabel
	_ = options

	m, err := matrixFactoryCreate(qrCode)
	if err != nil {
		return nil, err
	}

	return result.NewConsole(m, serializeTextMatrix(m, "██", "  ")), nil
}
