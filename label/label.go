package label

import (
	qrcolor "github.com/brainplusplus/go-qr-code/color"
	fontpkg "github.com/brainplusplus/go-qr-code/label/font"
	marginpkg "github.com/brainplusplus/go-qr-code/label/margin"
)

type Label struct {
	text      string
	font      *fontpkg.Font
	alignment Alignment
	margin    *marginpkg.Margin
	textColor *qrcolor.Color
}

type Option func(*Label)

func New(text string, opts ...Option) *Label {
	l := &Label{
		text:      text,
		font:      fontpkg.Default(16),
		alignment: AlignmentCenter,
		margin:    marginpkg.New(0, 10, 10, 10),
		textColor: qrcolor.New(0, 0, 0),
	}

	for _, opt := range opts {
		if opt != nil {
			opt(l)
		}
	}

	if l.font == nil {
		l.font = fontpkg.Default(16)
	}
	if l.margin == nil {
		l.margin = marginpkg.New(0, 10, 10, 10)
	}
	if l.textColor == nil {
		l.textColor = qrcolor.New(0, 0, 0)
	}

	return l
}

func WithFont(font *fontpkg.Font) Option {
	return func(label *Label) {
		label.font = font
	}
}

func WithAlignment(alignment Alignment) Option {
	return func(label *Label) {
		label.alignment = alignment
	}
}

func WithMargin(margin *marginpkg.Margin) Option {
	return func(label *Label) {
		label.margin = margin
	}
}

func WithTextColor(color *qrcolor.Color) Option {
	return func(label *Label) {
		label.textColor = color
	}
}

func (l *Label) Text() string {
	return l.text
}

func (l *Label) Font() *fontpkg.Font {
	return l.font
}

func (l *Label) Alignment() Alignment {
	return l.alignment
}

func (l *Label) Margin() *marginpkg.Margin {
	return l.margin
}

func (l *Label) TextColor() *qrcolor.Color {
	return l.textColor
}
