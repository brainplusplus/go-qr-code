package color

import (
	"fmt"
	stdcolor "image/color"
	"math"
)

type Color struct {
	red   uint8
	green uint8
	blue  uint8
	alpha uint8
}

func New(red, green, blue int, alpha ...int) *Color {
	a := 0
	if len(alpha) > 0 {
		a = alpha[0]
	}

	return &Color{
		red:   clamp(red),
		green: clamp(green),
		blue:  clamp(blue),
		alpha: clampAlpha(a),
	}
}

func (c *Color) Red() uint8 {
	return c.red
}

func (c *Color) Green() uint8 {
	return c.green
}

func (c *Color) Blue() uint8 {
	return c.blue
}

func (c *Color) Alpha() uint8 {
	return c.alpha
}

func (c *Color) Opacity() float64 {
	return 1 - float64(c.alpha)/127
}

func (c *Color) Hex() string {
	return fmt.Sprintf("#%02x%02x%02x", c.red, c.green, c.blue)
}

func (c *Color) NRGBA() stdcolor.NRGBA {
	opacity := uint8(math.Round(c.Opacity() * 255))
	return stdcolor.NRGBA{R: c.red, G: c.green, B: c.blue, A: opacity}
}

func clamp(value int) uint8 {
	if value < 0 {
		return 0
	}
	if value > 255 {
		return 255
	}
	return uint8(value)
}

func clampAlpha(value int) uint8 {
	if value < 0 {
		return 0
	}
	if value > 127 {
		return 127
	}
	return uint8(value)
}
