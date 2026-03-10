package matrix_test

import (
	"testing"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/matrix"
)

func TestMatrixMarginModeKeepsRequestedOuterSize(t *testing.T) {
	m, err := matrix.New(squareModules(41), 400, 5, qrcode.RoundBlockSizeModeMargin)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := m.BlockSize(); got != 9 {
		t.Fatalf("unexpected block size: %v", got)
	}
	if got := m.InnerSize(); got != 369 {
		t.Fatalf("unexpected inner size: %d", got)
	}
	if got := m.OuterSize(); got != 410 {
		t.Fatalf("unexpected outer size: %d", got)
	}
	if got := m.MarginLeft(); got != 20 {
		t.Fatalf("unexpected left margin: %d", got)
	}
	if got := m.MarginRight(); got != 21 {
		t.Fatalf("unexpected right margin: %d", got)
	}
}

func TestMatrixEnlargeModeExpandsOutput(t *testing.T) {
	m, err := matrix.New(squareModules(41), 400, 5, qrcode.RoundBlockSizeModeEnlarge)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := m.BlockSize(); got != 10 {
		t.Fatalf("unexpected block size: %v", got)
	}
	if got := m.InnerSize(); got != 410 {
		t.Fatalf("unexpected inner size: %d", got)
	}
	if got := m.OuterSize(); got != 420 {
		t.Fatalf("unexpected outer size: %d", got)
	}
	if got := m.MarginLeft(); got != 5 {
		t.Fatalf("unexpected left margin: %d", got)
	}
	if got := m.MarginRight(); got != 5 {
		t.Fatalf("unexpected right margin: %d", got)
	}
}

func TestMatrixShrinkModeReducesOutput(t *testing.T) {
	m, err := matrix.New(squareModules(41), 400, 5, qrcode.RoundBlockSizeModeShrink)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := m.BlockSize(); got != 9 {
		t.Fatalf("unexpected block size: %v", got)
	}
	if got := m.InnerSize(); got != 369 {
		t.Fatalf("unexpected inner size: %d", got)
	}
	if got := m.OuterSize(); got != 379 {
		t.Fatalf("unexpected outer size: %d", got)
	}
}

func TestMatrixNoneModeKeepsFractionalBlockSize(t *testing.T) {
	m, err := matrix.New(squareModules(41), 400, 5, qrcode.RoundBlockSizeModeNone)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := m.BlockSize(); got != 400.0/41.0 {
		t.Fatalf("unexpected block size: %v", got)
	}
	if got := m.InnerSize(); got != 400 {
		t.Fatalf("unexpected inner size: %d", got)
	}
	if got := m.OuterSize(); got != 410 {
		t.Fatalf("unexpected outer size: %d", got)
	}
}

func squareModules(size int) [][]bool {
	modules := make([][]bool, size)
	for y := range size {
		modules[y] = make([]bool, size)
		for x := range size {
			modules[y][x] = (x+y)%2 == 0
		}
	}

	return modules
}
