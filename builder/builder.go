package builder

import (
	qrcode "github.com/brainplusplus/go-qr-code"
	qrcolor "github.com/brainplusplus/go-qr-code/color"
	"github.com/brainplusplus/go-qr-code/encoding"
	"github.com/brainplusplus/go-qr-code/label"
	fontpkg "github.com/brainplusplus/go-qr-code/label/font"
	marginpkg "github.com/brainplusplus/go-qr-code/label/margin"
	"github.com/brainplusplus/go-qr-code/logo"
	"github.com/brainplusplus/go-qr-code/writer"
	"github.com/brainplusplus/go-qr-code/writer/result"
)

type Builder struct {
	writer                 writer.Writer
	writerOptions          map[string]any
	validateResult         bool
	data                   string
	encoding               *encoding.Encoding
	errorCorrectionLevel   qrcode.ErrorCorrectionLevel
	size                   int
	margin                 int
	roundBlockSizeMode     qrcode.RoundBlockSizeMode
	foregroundColor        *qrcolor.Color
	backgroundColor        *qrcolor.Color
	labelText              string
	labelFont              *fontpkg.Font
	labelAlignment         label.Alignment
	labelMargin            *marginpkg.Margin
	labelTextColor         *qrcolor.Color
	logoPath               string
	logoResizeToWidth      *int
	logoResizeToHeight     *int
	logoPunchoutBackground bool
}

type Option func(*Builder)

func New(opts ...Option) *Builder {
	b := &Builder{
		writer:               writer.NewPNGWriter(),
		writerOptions:        map[string]any{},
		encoding:             encoding.New("UTF-8"),
		errorCorrectionLevel: qrcode.ErrorCorrectionLevelLow,
		size:                 300,
		margin:               10,
		roundBlockSizeMode:   qrcode.RoundBlockSizeModeMargin,
		foregroundColor:      qrcolor.New(0, 0, 0),
		backgroundColor:      qrcolor.New(255, 255, 255),
		labelFont:            fontpkg.Default(16),
		labelAlignment:       label.AlignmentCenter,
		labelMargin:          marginpkg.New(0, 10, 10, 10),
		labelTextColor:       qrcolor.New(0, 0, 0),
	}

	for _, opt := range opts {
		if opt != nil {
			opt(b)
		}
	}

	if b.writer == nil {
		b.writer = writer.NewPNGWriter()
	}
	if b.writerOptions == nil {
		b.writerOptions = map[string]any{}
	}

	return b
}

func Create() *Builder {
	return New()
}

func WithWriter(value writer.Writer) Option {
	return func(builder *Builder) {
		builder.writer = value
	}
}

func WithWriterOptions(value map[string]any) Option {
	return func(builder *Builder) {
		builder.writerOptions = cloneMap(value)
	}
}

func WithValidateResult(validate bool) Option {
	return func(builder *Builder) {
		builder.validateResult = validate
	}
}

func WithData(data string) Option {
	return func(builder *Builder) {
		builder.data = data
	}
}

func WithEncoding(value *encoding.Encoding) Option {
	return func(builder *Builder) {
		builder.encoding = value
	}
}

func WithErrorCorrectionLevel(value qrcode.ErrorCorrectionLevel) Option {
	return func(builder *Builder) {
		builder.errorCorrectionLevel = value
	}
}

func WithSize(value int) Option {
	return func(builder *Builder) {
		builder.size = value
	}
}

func WithMargin(value int) Option {
	return func(builder *Builder) {
		builder.margin = value
	}
}

func WithRoundBlockSizeMode(value qrcode.RoundBlockSizeMode) Option {
	return func(builder *Builder) {
		builder.roundBlockSizeMode = value
	}
}

func WithForegroundColor(value *qrcolor.Color) Option {
	return func(builder *Builder) {
		builder.foregroundColor = value
	}
}

func WithBackgroundColor(value *qrcolor.Color) Option {
	return func(builder *Builder) {
		builder.backgroundColor = value
	}
}

func WithLabelText(value string) Option {
	return func(builder *Builder) {
		builder.labelText = value
	}
}

func WithLabelFont(value *fontpkg.Font) Option {
	return func(builder *Builder) {
		builder.labelFont = value
	}
}

func WithLabelAlignment(value label.Alignment) Option {
	return func(builder *Builder) {
		builder.labelAlignment = value
	}
}

func WithLabelMargin(value *marginpkg.Margin) Option {
	return func(builder *Builder) {
		builder.labelMargin = value
	}
}

func WithLabelTextColor(value *qrcolor.Color) Option {
	return func(builder *Builder) {
		builder.labelTextColor = value
	}
}

func WithLogoPath(value string) Option {
	return func(builder *Builder) {
		builder.logoPath = value
	}
}

func WithLogoResizeToWidth(value int) Option {
	return func(builder *Builder) {
		builder.logoResizeToWidth = &value
	}
}

func WithLogoResizeToHeight(value int) Option {
	return func(builder *Builder) {
		builder.logoResizeToHeight = &value
	}
}

func WithLogoPunchoutBackground(value bool) Option {
	return func(builder *Builder) {
		builder.logoPunchoutBackground = value
	}
}

func (b *Builder) Writer(value writer.Writer) *Builder {
	WithWriter(value)(b)
	return b
}

func (b *Builder) WriterOptions(value map[string]any) *Builder {
	WithWriterOptions(value)(b)
	return b
}

func (b *Builder) ValidateResult(validate bool) *Builder {
	WithValidateResult(validate)(b)
	return b
}

func (b *Builder) Data(value string) *Builder {
	WithData(value)(b)
	return b
}

func (b *Builder) Encoding(value *encoding.Encoding) *Builder {
	WithEncoding(value)(b)
	return b
}

func (b *Builder) ErrorCorrectionLevel(value qrcode.ErrorCorrectionLevel) *Builder {
	WithErrorCorrectionLevel(value)(b)
	return b
}

func (b *Builder) Size(value int) *Builder {
	WithSize(value)(b)
	return b
}

func (b *Builder) Margin(value int) *Builder {
	WithMargin(value)(b)
	return b
}

func (b *Builder) RoundBlockSizeMode(value qrcode.RoundBlockSizeMode) *Builder {
	WithRoundBlockSizeMode(value)(b)
	return b
}

func (b *Builder) ForegroundColor(value *qrcolor.Color) *Builder {
	WithForegroundColor(value)(b)
	return b
}

func (b *Builder) BackgroundColor(value *qrcolor.Color) *Builder {
	WithBackgroundColor(value)(b)
	return b
}

func (b *Builder) LabelText(value string) *Builder {
	WithLabelText(value)(b)
	return b
}

func (b *Builder) LabelFont(value *fontpkg.Font) *Builder {
	WithLabelFont(value)(b)
	return b
}

func (b *Builder) LabelAlignment(value label.Alignment) *Builder {
	WithLabelAlignment(value)(b)
	return b
}

func (b *Builder) LabelMargin(value *marginpkg.Margin) *Builder {
	WithLabelMargin(value)(b)
	return b
}

func (b *Builder) LabelTextColor(value *qrcolor.Color) *Builder {
	WithLabelTextColor(value)(b)
	return b
}

func (b *Builder) LogoPath(value string) *Builder {
	WithLogoPath(value)(b)
	return b
}

func (b *Builder) LogoResizeToWidth(value int) *Builder {
	WithLogoResizeToWidth(value)(b)
	return b
}

func (b *Builder) LogoResizeToHeight(value int) *Builder {
	WithLogoResizeToHeight(value)(b)
	return b
}

func (b *Builder) LogoPunchoutBackground(value bool) *Builder {
	WithLogoPunchoutBackground(value)(b)
	return b
}

func (b *Builder) Build(opts ...Option) (result.Result, error) {
	clone := b.clone()
	for _, opt := range opts {
		if opt != nil {
			opt(clone)
		}
	}

	qr := qrcode.New(
		clone.data,
		qrcode.WithEncoding(clone.encoding),
		qrcode.WithErrorCorrectionLevel(clone.errorCorrectionLevel),
		qrcode.WithSize(clone.size),
		qrcode.WithMargin(clone.margin),
		qrcode.WithRoundBlockSizeMode(clone.roundBlockSizeMode),
		qrcode.WithForegroundColor(clone.foregroundColor),
		qrcode.WithBackgroundColor(clone.backgroundColor),
	)

	result, err := clone.writer.Write(qr, clone.logo(), clone.label(), clone.writerOptions)
	if err != nil {
		return nil, err
	}

	if clone.validateResult {
		validatingWriter, ok := clone.writer.(writer.ValidatingWriter)
		if !ok {
			return nil, writer.ErrValidationNotSupported
		}
		if err := validatingWriter.ValidateResult(result, qr.Data()); err != nil {
			return nil, err
		}
	}

	return result, nil
}

func (b *Builder) clone() *Builder {
	clone := *b
	clone.writerOptions = cloneMap(b.writerOptions)
	return &clone
}

func (b *Builder) logo() *logo.Logo {
	if b.logoPath == "" {
		return nil
	}

	options := make([]logo.Option, 0, 3)
	if b.logoResizeToWidth != nil {
		options = append(options, logo.WithResizeToWidth(*b.logoResizeToWidth))
	}
	if b.logoResizeToHeight != nil {
		options = append(options, logo.WithResizeToHeight(*b.logoResizeToHeight))
	}
	if b.logoPunchoutBackground {
		options = append(options, logo.WithPunchoutBackground(true))
	}

	return logo.New(b.logoPath, options...)
}

func (b *Builder) label() *label.Label {
	if b.labelText == "" {
		return nil
	}

	return label.New(
		b.labelText,
		label.WithFont(b.labelFont),
		label.WithAlignment(b.labelAlignment),
		label.WithMargin(b.labelMargin),
		label.WithTextColor(b.labelTextColor),
	)
}

func cloneMap(source map[string]any) map[string]any {
	if source == nil {
		return map[string]any{}
	}

	clone := make(map[string]any, len(source))
	for key, value := range source {
		clone[key] = value
	}
	return clone
}
