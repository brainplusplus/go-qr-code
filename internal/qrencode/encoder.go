package qrencode

import (
	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/makiuchi-d/gozxing"
	makiuchidecoder "github.com/makiuchi-d/gozxing/qrcode/decoder"
	makiuchiencoder "github.com/makiuchi-d/gozxing/qrcode/encoder"
)

func EncodeModules(qr *qrcode.QRCode) ([][]bool, error) {
	if err := qr.Encoding().Validate(); err != nil {
		return nil, err
	}

	hints := make(map[gozxing.EncodeHintType]interface{})
	if qr.Encoding().RequiresECI() {
		hints[gozxing.EncodeHintType_CHARACTER_SET] = qr.Encoding().String()
	}

	encoded, err := makiuchiencoder.Encoder_encode(qr.Data(), toMakiuchiErrorCorrectionLevel(qr.ErrorCorrectionLevel()), hints)
	if err != nil {
		return nil, err
	}

	raw := encoded.GetMatrix()
	modules := make([][]bool, raw.GetHeight())
	for y := 0; y < raw.GetHeight(); y++ {
		modules[y] = make([]bool, raw.GetWidth())
		for x := 0; x < raw.GetWidth(); x++ {
			modules[y][x] = raw.Get(x, y) == 1
		}
	}

	return modules, nil
}

func toMakiuchiErrorCorrectionLevel(level qrcode.ErrorCorrectionLevel) makiuchidecoder.ErrorCorrectionLevel {
	switch level {
	case qrcode.ErrorCorrectionLevelHigh:
		return makiuchidecoder.ErrorCorrectionLevel_H
	case qrcode.ErrorCorrectionLevelMedium:
		return makiuchidecoder.ErrorCorrectionLevel_M
	case qrcode.ErrorCorrectionLevelQuartile:
		return makiuchidecoder.ErrorCorrectionLevel_Q
	default:
		return makiuchidecoder.ErrorCorrectionLevel_L
	}
}
