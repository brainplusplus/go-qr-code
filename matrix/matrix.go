package matrix

import (
	"errors"
	"math"

	qrcode "github.com/brainplusplus/go-qr-code"
)

var ErrBlockSizeTooSmall = errors.New("too much data: increase image dimensions or lower error correction level")

type Matrix struct {
	modules     [][]bool
	blockSize   float64
	innerSize   int
	outerSize   int
	marginLeft  int
	marginRight int
}

func New(modules [][]bool, size, margin int, roundBlockSizeMode qrcode.RoundBlockSizeMode) (*Matrix, error) {
	blockCount := len(modules)
	blockSize := float64(size) / float64(blockCount)
	innerSize := size
	outerSize := size + 2*margin

	switch roundBlockSizeMode {
	case qrcode.RoundBlockSizeModeEnlarge:
		blockSize = math.Ceil(blockSize)
		innerSize = int(blockSize) * blockCount
		outerSize = innerSize + 2*margin
	case qrcode.RoundBlockSizeModeShrink:
		blockSize = math.Floor(blockSize)
		innerSize = int(blockSize) * blockCount
		outerSize = innerSize + 2*margin
	case qrcode.RoundBlockSizeModeMargin:
		blockSize = math.Floor(blockSize)
		innerSize = int(blockSize) * blockCount
	}

	if blockSize < 1 {
		return nil, ErrBlockSizeTooSmall
	}

	marginLeft := (outerSize - innerSize) / 2
	marginRight := outerSize - innerSize - marginLeft

	return &Matrix{
		modules:     modules,
		blockSize:   blockSize,
		innerSize:   innerSize,
		outerSize:   outerSize,
		marginLeft:  marginLeft,
		marginRight: marginRight,
	}, nil
}

func (m *Matrix) Modules() [][]bool {
	return m.modules
}

func (m *Matrix) BlockValue(rowIndex, columnIndex int) bool {
	return m.modules[rowIndex][columnIndex]
}

func (m *Matrix) BlockCount() int {
	return len(m.modules)
}

func (m *Matrix) BlockSize() float64 {
	return m.blockSize
}

func (m *Matrix) InnerSize() int {
	return m.innerSize
}

func (m *Matrix) OuterSize() int {
	return m.outerSize
}

func (m *Matrix) MarginLeft() int {
	return m.marginLeft
}

func (m *Matrix) MarginRight() int {
	return m.marginRight
}
