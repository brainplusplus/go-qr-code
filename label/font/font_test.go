package font_test

import (
	"strings"
	"testing"

	labelfont "github.com/brainplusplus/go-qr-code/label/font"
	xfont "golang.org/x/image/font"
)

func TestOpenSansLoadsBundledFace(t *testing.T) {
	openSans := labelfont.OpenSans(20)
	if got := openSans.Path(); !strings.Contains(got, "open_sans.ttf") {
		t.Fatalf("unexpected font path: %s", got)
	}

	face, err := openSans.LoadFace()
	if err != nil {
		t.Fatalf("load face failed: %v", err)
	}

	if got := xfont.MeasureString(face, "Open Sans").Round(); got <= 0 {
		t.Fatalf("unexpected measured width: %d", got)
	}
}

func TestNotoSansLoadsBundledFace(t *testing.T) {
	notoSans := labelfont.NotoSans(18)
	if got := notoSans.Path(); !strings.Contains(got, "noto_sans.ttf") {
		t.Fatalf("unexpected font path: %s", got)
	}

	face, err := notoSans.LoadFace()
	if err != nil {
		t.Fatalf("load face failed: %v", err)
	}

	if got := xfont.MeasureString(face, "Noto Sans").Round(); got <= 0 {
		t.Fatalf("unexpected measured width: %d", got)
	}
}
