package writer

import (
	"image/png"
	"testing"
)

func TestCompressionLevelNegativeOneUsesDefaultCompression(t *testing.T) {
	if got := compressionLevel(map[string]any{WRITER_OPTION_COMPRESSION_LEVEL: -1}); got != png.DefaultCompression {
		t.Fatalf("unexpected compression level: %v", got)
	}
}
