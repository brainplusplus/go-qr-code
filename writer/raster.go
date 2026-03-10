package writer

import (
	"fmt"
	"image"
	stdcolor "image/color"
	"image/draw"
	"os"
	"strings"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/label"
	"github.com/brainplusplus/go-qr-code/logo"
	"github.com/brainplusplus/go-qr-code/matrix"
	xdraw "golang.org/x/image/draw"
	xfont "golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

type rasterOutput struct {
	image  *image.NRGBA
	matrix *matrix.Matrix
}

func renderRaster(qrCode *qrcode.QRCode, logoImage *logo.Logo, qrLabel *label.Label) (*rasterOutput, error) {
	if qrLabel != nil && strings.Contains(qrLabel.Text(), "\n") {
		return nil, ErrLabelLineBreaks
	}

	m, err := matrix.NewFactory().Create(qrCode)
	if err != nil {
		return nil, err
	}

	labelFace, labelMetrics, labelWidth, labelHeight, err := loadLabelFace(qrLabel)
	if err != nil {
		return nil, err
	}

	targetHeight := m.OuterSize()
	if qrLabel != nil {
		targetHeight += qrLabel.Margin().Top() + labelHeight + qrLabel.Margin().Bottom()
	}

	target := image.NewNRGBA(image.Rect(0, 0, m.OuterSize(), targetHeight))
	draw.Draw(target, target.Bounds(), image.NewUniform(qrCode.BackgroundColor().NRGBA()), image.Point{}, draw.Src)

	paintMatrix(target, m, qrCode)

	if logoImage != nil {
		if err := addLogo(target, m, qrCode, logoImage); err != nil {
			return nil, err
		}
	}

	if qrLabel != nil {
		drawLabel(target, qrLabel, labelFace, labelMetrics, labelWidth, m.OuterSize())
	}

	return &rasterOutput{image: target, matrix: m}, nil
}

func paintMatrix(target *image.NRGBA, m *matrix.Matrix, qrCode *qrcode.QRCode) {
	baseBlockSize := int(m.BlockSize())
	if qrCode.RoundBlockSizeMode() == qrcode.RoundBlockSizeModeNone {
		baseBlockSize = 10
	}

	base := image.NewNRGBA(image.Rect(0, 0, m.BlockCount()*baseBlockSize, m.BlockCount()*baseBlockSize))
	foreground := qrCode.ForegroundColor().NRGBA()
	for y := 0; y < m.BlockCount(); y++ {
		for x := 0; x < m.BlockCount(); x++ {
			if !m.BlockValue(y, x) {
				continue
			}
			rect := image.Rect(x*baseBlockSize, y*baseBlockSize, (x+1)*baseBlockSize, (y+1)*baseBlockSize)
			draw.Draw(base, rect, image.NewUniform(foreground), image.Point{}, draw.Src)
		}
	}

	qrRect := image.Rect(m.MarginLeft(), m.MarginLeft(), m.MarginLeft()+m.InnerSize(), m.MarginLeft()+m.InnerSize())
	xdraw.NearestNeighbor.Scale(target, qrRect, base, base.Bounds(), draw.Over, nil)
}

func loadLabelFace(qrLabel *label.Label) (xfont.Face, xfont.Metrics, int, int, error) {
	if qrLabel == nil {
		return nil, xfont.Metrics{}, 0, 0, nil
	}

	face, err := qrLabel.Font().LoadFace()
	if err != nil {
		return nil, xfont.Metrics{}, 0, 0, err
	}

	metrics := face.Metrics()
	width := xfont.MeasureString(face, qrLabel.Text()).Round()
	height := (metrics.Ascent + metrics.Descent).Round()

	return face, metrics, width, height, nil
}

func drawLabel(target *image.NRGBA, qrLabel *label.Label, face xfont.Face, metrics xfont.Metrics, textWidth, qrHeight int) {
	x := (target.Bounds().Dx() - textWidth) / 2
	switch qrLabel.Alignment() {
	case label.AlignmentLeft:
		x = qrLabel.Margin().Left()
	case label.AlignmentRight:
		x = target.Bounds().Dx() - qrLabel.Margin().Right() - textWidth
	}

	y := qrHeight + qrLabel.Margin().Top() + metrics.Ascent.Round()
	d := &xfont.Drawer{
		Dst:  target,
		Src:  image.NewUniform(qrLabel.TextColor().NRGBA()),
		Face: face,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(qrLabel.Text())
}

func addLogo(target *image.NRGBA, m *matrix.Matrix, qrCode *qrcode.QRCode, logoImage *logo.Logo) error {
	if logoImage.IsSVG() {
		return ErrSVGLogoNotSupported
	}

	file, err := os.Open(logoImage.Path())
	if err != nil {
		return fmt.Errorf("read logo image: %w", err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return fmt.Errorf("decode logo image: %w", err)
	}

	width, height := logoSize(img.Bounds().Dx(), img.Bounds().Dy(), logoImage)
	resized := image.NewNRGBA(image.Rect(0, 0, width, height))
	xdraw.CatmullRom.Scale(resized, resized.Bounds(), img, img.Bounds(), draw.Over, nil)

	x := m.OuterSize()/2 - width/2
	y := m.OuterSize()/2 - height/2
	logoRect := image.Rect(x, y, x+width, y+height)
	if logoImage.PunchoutBackground() {
		draw.Draw(target, logoRect, image.NewUniform(stdcolor.NRGBA(qrCode.BackgroundColor().NRGBA())), image.Point{}, draw.Src)
	}
	draw.Draw(target, logoRect, resized, image.Point{}, draw.Over)

	return nil
}

func logoSize(sourceWidth, sourceHeight int, logoImage *logo.Logo) (int, int) {
	width := sourceWidth
	height := sourceHeight

	if logoImage.ResizeToWidth() != nil && logoImage.ResizeToHeight() != nil {
		return *logoImage.ResizeToWidth(), *logoImage.ResizeToHeight()
	}
	if logoImage.ResizeToWidth() != nil {
		width = *logoImage.ResizeToWidth()
		height = int(float64(sourceHeight) * (float64(width) / float64(sourceWidth)))
		return width, height
	}
	if logoImage.ResizeToHeight() != nil {
		height = *logoImage.ResizeToHeight()
		width = int(float64(sourceWidth) * (float64(height) / float64(sourceHeight)))
	}

	return width, height
}
