package font

import (
	_ "embed"
	"fmt"
	"os"

	xfont "golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/opentype"
)

var (
	//go:embed assets/open_sans.ttf
	openSansData []byte
	//go:embed assets/noto_sans.ttf
	notoSansData []byte
)

type Font struct {
	path string
	size float64
	data []byte
}

func New(path string, size float64) *Font {
	return &Font{path: path, size: normalizeSize(size)}
}

func Default(size float64) *Font {
	return OpenSans(size)
}

func OpenSans(size float64) *Font {
	return bundled("label/font/assets/open_sans.ttf", size, openSansData)
}

func NotoSans(size float64) *Font {
	return bundled("label/font/assets/noto_sans.ttf", size, notoSansData)
}

func (f *Font) Path() string {
	if f == nil {
		return ""
	}

	return f.path
}

func (f *Font) Size() float64 {
	if f == nil || f.size <= 0 {
		return 16
	}

	return f.size
}

func (f *Font) LoadFace() (xfont.Face, error) {
	if f == nil {
		return basicfont.Face7x13, nil
	}

	data := f.data
	if len(data) == 0 {
		if f.path == "" {
			return basicfont.Face7x13, nil
		}

		fileData, err := os.ReadFile(f.path)
		if err != nil {
			return nil, fmt.Errorf("invalid font path %q: %w", f.path, err)
		}
		data = fileData
	}

	parsed, err := opentype.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("parse font %q: %w", f.path, err)
	}

	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: f.Size(), DPI: 72, Hinting: xfont.HintingFull})
	if err != nil {
		return nil, fmt.Errorf("create font face %q: %w", f.path, err)
	}

	return face, nil
}

func bundled(path string, size float64, data []byte) *Font {
	return &Font{path: path, size: normalizeSize(size), data: data}
}

func normalizeSize(size float64) float64 {
	if size <= 0 {
		return 16
	}

	return size
}
