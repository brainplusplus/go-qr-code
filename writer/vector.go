package writer

import "github.com/brainplusplus/go-qr-code/matrix"

type vectorCell struct {
	X    int
	Y    int
	Size int
}

func vectorCells(m *matrix.Matrix) []vectorCell {
	if m == nil {
		return nil
	}

	cellSize := int(m.BlockSize())
	if cellSize <= 0 {
		cellSize = 1
	}

	cells := make([]vectorCell, 0, m.BlockCount()*m.BlockCount()/2)
	for y := 0; y < m.BlockCount(); y++ {
		for x := 0; x < m.BlockCount(); x++ {
			if !m.BlockValue(y, x) {
				continue
			}
			cells = append(cells, vectorCell{X: x, Y: y, Size: cellSize})
		}
	}

	return cells
}
