package qrcode

import (
	qrcolor "github.com/brainplusplus/go-qr-code/color"
	"github.com/brainplusplus/go-qr-code/encoding"
)

type ErrorCorrectionLevel string

const (
	ErrorCorrectionLevelHigh     ErrorCorrectionLevel = "high"
	ErrorCorrectionLevelLow      ErrorCorrectionLevel = "low"
	ErrorCorrectionLevelMedium   ErrorCorrectionLevel = "medium"
	ErrorCorrectionLevelQuartile ErrorCorrectionLevel = "quartile"
)

type RoundBlockSizeMode string

const (
	RoundBlockSizeModeEnlarge RoundBlockSizeMode = "enlarge"
	RoundBlockSizeModeMargin  RoundBlockSizeMode = "margin"
	RoundBlockSizeModeNone    RoundBlockSizeMode = "none"
	RoundBlockSizeModeShrink  RoundBlockSizeMode = "shrink"
)

type QRCode struct {
	data                 string
	encoding             *encoding.Encoding
	errorCorrectionLevel ErrorCorrectionLevel
	size                 int
	margin               int
	roundBlockSizeMode   RoundBlockSizeMode
	foregroundColor      *qrcolor.Color
	backgroundColor      *qrcolor.Color
}

type Option func(*QRCode)

func New(data string, opts ...Option) *QRCode {
	qr := &QRCode{
		data:                 data,
		encoding:             encoding.New("UTF-8"),
		errorCorrectionLevel: ErrorCorrectionLevelLow,
		size:                 300,
		margin:               10,
		roundBlockSizeMode:   RoundBlockSizeModeMargin,
		foregroundColor:      qrcolor.New(0, 0, 0),
		backgroundColor:      qrcolor.New(255, 255, 255),
	}

	for _, opt := range opts {
		if opt != nil {
			opt(qr)
		}
	}

	if qr.encoding == nil {
		qr.encoding = encoding.New("UTF-8")
	}
	if qr.foregroundColor == nil {
		qr.foregroundColor = qrcolor.New(0, 0, 0)
	}
	if qr.backgroundColor == nil {
		qr.backgroundColor = qrcolor.New(255, 255, 255)
	}

	return qr
}

func WithEncoding(value *encoding.Encoding) Option {
	return func(qr *QRCode) {
		qr.encoding = value
	}
}

func WithErrorCorrectionLevel(level ErrorCorrectionLevel) Option {
	return func(qr *QRCode) {
		qr.errorCorrectionLevel = level
	}
}

func WithSize(size int) Option {
	return func(qr *QRCode) {
		qr.size = size
	}
}

func WithMargin(margin int) Option {
	return func(qr *QRCode) {
		qr.margin = margin
	}
}

func WithRoundBlockSizeMode(mode RoundBlockSizeMode) Option {
	return func(qr *QRCode) {
		qr.roundBlockSizeMode = mode
	}
}

func WithForegroundColor(color *qrcolor.Color) Option {
	return func(qr *QRCode) {
		qr.foregroundColor = color
	}
}

func WithBackgroundColor(color *qrcolor.Color) Option {
	return func(qr *QRCode) {
		qr.backgroundColor = color
	}
}

func (q *QRCode) Data() string {
	return q.data
}

func (q *QRCode) Encoding() *encoding.Encoding {
	return q.encoding
}

func (q *QRCode) ErrorCorrectionLevel() ErrorCorrectionLevel {
	return q.errorCorrectionLevel
}

func (q *QRCode) Size() int {
	return q.size
}

func (q *QRCode) Margin() int {
	return q.margin
}

func (q *QRCode) RoundBlockSizeMode() RoundBlockSizeMode {
	return q.roundBlockSizeMode
}

func (q *QRCode) ForegroundColor() *qrcolor.Color {
	return q.foregroundColor
}

func (q *QRCode) BackgroundColor() *qrcolor.Color {
	return q.backgroundColor
}
