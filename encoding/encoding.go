package encoding

import (
	"fmt"
	"strings"

	textencoding "golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

const defaultEncoding = "UTF-8"

type definition struct {
	canonical string
	aliases   []string
	encoder   textencoding.Encoding
	eciValue  int
}

type Encoding struct {
	raw       string
	canonical string
	encoder   textencoding.Encoding
	eciValue  int
	supported bool
}

var definitions = []*definition{
	{canonical: "UTF-8", aliases: []string{"UTF8"}, encoder: unicode.UTF8, eciValue: 26},
	{canonical: "ISO-8859-1", aliases: []string{"ISO8859-1", "ISO8859_1", "ISO88591", "LATIN1"}, encoder: charmap.ISO8859_1, eciValue: 1},
	{canonical: "ISO-8859-2", aliases: []string{"ISO8859-2", "ISO8859_2", "ISO88592"}, encoder: charmap.ISO8859_2, eciValue: 4},
	{canonical: "ISO-8859-3", aliases: []string{"ISO8859-3", "ISO8859_3", "ISO88593"}, encoder: charmap.ISO8859_3, eciValue: 5},
	{canonical: "ISO-8859-4", aliases: []string{"ISO8859-4", "ISO8859_4", "ISO88594"}, encoder: charmap.ISO8859_4, eciValue: 6},
	{canonical: "ISO-8859-5", aliases: []string{"ISO8859-5", "ISO8859_5", "ISO88595"}, encoder: charmap.ISO8859_5, eciValue: 7},
	{canonical: "ISO-8859-6", aliases: []string{"ISO8859-6", "ISO8859_6", "ISO88596"}, encoder: charmap.ISO8859_6, eciValue: 8},
	{canonical: "ISO-8859-7", aliases: []string{"ISO8859-7", "ISO8859_7", "ISO88597"}, encoder: charmap.ISO8859_7, eciValue: 9},
	{canonical: "ISO-8859-8", aliases: []string{"ISO8859-8", "ISO8859_8", "ISO88598"}, encoder: charmap.ISO8859_8, eciValue: 10},
	{canonical: "ISO-8859-9", aliases: []string{"ISO8859-9", "ISO8859_9", "ISO88599"}, encoder: charmap.ISO8859_9, eciValue: 11},
	{canonical: "ISO-8859-10", aliases: []string{"ISO8859-10", "ISO8859_10", "ISO885910"}, encoder: charmap.ISO8859_10, eciValue: 12},
	{canonical: "ISO-8859-11", aliases: []string{"ISO8859-11", "ISO8859_11", "ISO885911"}, encoder: charmap.Windows874, eciValue: 13},
	{canonical: "ISO-8859-13", aliases: []string{"ISO8859-13", "ISO8859_13", "ISO885913"}, encoder: charmap.ISO8859_13, eciValue: 15},
	{canonical: "ISO-8859-14", aliases: []string{"ISO8859-14", "ISO8859_14", "ISO885914"}, encoder: charmap.ISO8859_14, eciValue: 16},
	{canonical: "ISO-8859-15", aliases: []string{"ISO8859-15", "ISO8859_15", "ISO885915"}, encoder: charmap.ISO8859_15, eciValue: 17},
	{canonical: "ISO-8859-16", aliases: []string{"ISO8859-16", "ISO8859_16", "ISO885916"}, encoder: charmap.ISO8859_16, eciValue: 18},
	{canonical: "Shift_JIS", aliases: []string{"SHIFT_JIS", "SHIFT-JIS", "SJIS"}, encoder: japanese.ShiftJIS, eciValue: 20},
	{canonical: "windows-1250", aliases: []string{"WINDOWS1250", "WINDOWS-1250", "CP1250"}, encoder: charmap.Windows1250, eciValue: 21},
	{canonical: "windows-1251", aliases: []string{"WINDOWS1251", "WINDOWS-1251", "CP1251"}, encoder: charmap.Windows1251, eciValue: 22},
	{canonical: "windows-1252", aliases: []string{"WINDOWS1252", "WINDOWS-1252", "CP1252"}, encoder: charmap.Windows1252, eciValue: 23},
	{canonical: "windows-1256", aliases: []string{"WINDOWS1256", "WINDOWS-1256", "CP1256"}, encoder: charmap.Windows1256, eciValue: 24},
	{canonical: "UTF-16BE", aliases: []string{"UTF16BE", "UNICODEBIGUNMARKED", "UNICODEBIG"}, encoder: unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM), eciValue: 25},
	{canonical: "US-ASCII", aliases: []string{"ASCII", "USASCII"}, encoder: nil, eciValue: 27},
	{canonical: "Big5", aliases: []string{"BIG-5"}, encoder: traditionalchinese.Big5, eciValue: 28},
	{canonical: "GB18030", aliases: []string{"GB2312", "EUC_CN", "GBK"}, encoder: simplifiedchinese.GB18030, eciValue: 29},
	{canonical: "EUC-KR", aliases: []string{"EUC_KR", "EUCKR"}, encoder: korean.EUCKR, eciValue: 30},
}

var byName = buildDefinitions()

func New(value string) *Encoding {
	raw := strings.TrimSpace(value)
	if raw == "" {
		raw = defaultEncoding
	}

	if def, ok := byName[normalizeKey(raw)]; ok {
		return &Encoding{
			raw:       raw,
			canonical: def.canonical,
			encoder:   def.encoder,
			eciValue:  def.eciValue,
			supported: true,
		}
	}

	return &Encoding{raw: raw, canonical: raw, eciValue: -1}
}

func (e *Encoding) String() string {
	if e == nil || e.canonical == "" {
		return defaultEncoding
	}

	return e.canonical
}

func (e *Encoding) Supported() bool {
	return e == nil || e.supported
}

func (e *Encoding) Validate() error {
	if e == nil || e.supported {
		return nil
	}

	return fmt.Errorf("unsupported encoding %q", e.String())
}

func (e *Encoding) RequiresECI() bool {
	if e == nil || !e.supported {
		return false
	}

	return !strings.EqualFold(e.canonical, defaultEncoding)
}

func (e *Encoding) ECIValue() (int, bool) {
	if e == nil || !e.supported || e.eciValue < 0 {
		return 0, false
	}

	return e.eciValue, true
}

func (e *Encoding) EncodeString(value string) ([]byte, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}
	if e != nil && strings.EqualFold(e.canonical, "US-ASCII") {
		encoded := make([]byte, 0, len(value))
		for _, r := range value {
			if r > 0x7F {
				return nil, fmt.Errorf("encode %q with %s: rune %q is outside ASCII", value, e.String(), r)
			}
			encoded = append(encoded, byte(r))
		}
		return encoded, nil
	}
	if e == nil || e.encoder == nil || strings.EqualFold(e.canonical, defaultEncoding) {
		return []byte(value), nil
	}

	encoded, _, err := transform.String(e.encoder.NewEncoder(), value)
	if err != nil {
		return nil, fmt.Errorf("encode %q with %s: %w", value, e.String(), err)
	}

	return []byte(encoded), nil
}

func buildDefinitions() map[string]*definition {
	result := make(map[string]*definition, len(definitions)*4)
	for _, def := range definitions {
		result[normalizeKey(def.canonical)] = def
		for _, alias := range def.aliases {
			result[normalizeKey(alias)] = def
		}
	}
	return result
}

func normalizeKey(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, "_", "")
	value = strings.ReplaceAll(value, "-", "")
	value = strings.ReplaceAll(value, " ", "")
	return strings.ToUpper(value)
}
