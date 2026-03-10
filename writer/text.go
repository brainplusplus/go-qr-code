package writer

import (
	"bytes"

	"github.com/brainplusplus/go-qr-code/matrix"
)

func serializeTextMatrix(m *matrix.Matrix, on, off string) []byte {
	if m == nil {
		return nil
	}

	var buf bytes.Buffer
	for y := 0; y < m.BlockCount(); y++ {
		for x := 0; x < m.BlockCount(); x++ {
			if m.BlockValue(y, x) {
				buf.WriteString(on)
			} else {
				buf.WriteString(off)
			}
		}
		buf.WriteByte('\n')
	}

	return buf.Bytes()
}
