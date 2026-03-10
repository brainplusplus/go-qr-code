package matrix

import (
	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/internal/qrencode"
)

type Factory struct{}

func NewFactory() *Factory {
	return &Factory{}
}

func (f *Factory) Create(qr *qrcode.QRCode) (*Matrix, error) {
	modules, err := qrencode.EncodeModules(qr)
	if err != nil {
		return nil, err
	}

	return New(modules, qr.Size(), qr.Margin(), qr.RoundBlockSizeMode())
}
