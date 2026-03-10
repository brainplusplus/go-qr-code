package logo

import (
	"path/filepath"
	"strings"
)

func (l *Logo) IsSVG() bool {
	if l == nil {
		return false
	}

	return strings.EqualFold(filepath.Ext(l.path), ".svg")
}
