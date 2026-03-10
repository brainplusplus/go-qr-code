package writer

import (
	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/label"
	"github.com/brainplusplus/go-qr-code/logo"
	"github.com/brainplusplus/go-qr-code/writer/result"
)

type Writer interface {
	Write(qrCode *qrcode.QRCode, logo *logo.Logo, label *label.Label, options map[string]any) (result.Result, error)
}

type ValidatingWriter interface {
	ValidateResult(result result.Result, expectedData string) error
}
