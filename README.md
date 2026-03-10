# go-qr-code

`github.com/brainplusplus/go-qr-code` is a Go QR code library inspired by `endroid/qr-code`.

The library keeps the legacy-friendly flow already used in this repo - option-based builder, fluent builder, and direct writer usage - while expanding parity around encoding/ECI, writer coverage, logo/color configuration, and project-owned assets.

## Status

- QR generation now supports validated non-UTF-8 encodings with QR ECI-aware matrix generation.
- Writers now cover `PNG`, `SVG`, `GIF`, `WebP`, `PDF`, `EPS`, `Binary`, and `Console`.
- The fluent builder now exposes the missing high-value color, label-margin, label-text-color, and logo setters.
- Embedded mirror/reference trees have been removed; first-party tests and docs now use project-owned assets under `writer/testdata/` and `label/font/assets/`.

## Install

```bash
go get github.com/brainplusplus/go-qr-code
```

## Usage: fluent builder

```go
package main

import (
	"log"
	"path/filepath"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/builder"
	"github.com/brainplusplus/go-qr-code/color"
	"github.com/brainplusplus/go-qr-code/encoding"
	"github.com/brainplusplus/go-qr-code/label"
	fontpkg "github.com/brainplusplus/go-qr-code/label/font"
	marginpkg "github.com/brainplusplus/go-qr-code/label/margin"
	"github.com/brainplusplus/go-qr-code/writer"
)

func main() {
	result, err := builder.Create().
		Writer(writer.NewPNGWriter()).
		Data("Custom QR code contents").
		Encoding(encoding.New("UTF-8")).
		ErrorCorrectionLevel(qrcode.ErrorCorrectionLevelHigh).
		Size(500).
		Margin(10).
		RoundBlockSizeMode(qrcode.RoundBlockSizeModeMargin).
		ForegroundColor(color.New(1, 2, 3)).
		BackgroundColor(color.New(250, 251, 252)).
		LabelText("batch-qr").
		LabelFont(fontpkg.NotoSans(32)).
		LabelAlignment(label.AlignmentCenter).
		LabelMargin(marginpkg.New(4, 12, 12, 12)).
		LabelTextColor(color.New(10, 20, 30)).
		LogoPath(filepath.Join("writer", "testdata", "bender.png")).
		LogoResizeToWidth(40).
		LogoPunchoutBackground(true).
		Build()
	if err != nil {
		log.Fatal(err)
	}

	if err := result.SaveToFile("output/company-a/batch-1/qrcode.png"); err != nil {
		log.Fatal(err)
	}
}
```

## Usage: direct writer

```go
package main

import (
	"log"
	"path/filepath"

	qrcode "github.com/brainplusplus/go-qr-code"
	"github.com/brainplusplus/go-qr-code/encoding"
	"github.com/brainplusplus/go-qr-code/logo"
	"github.com/brainplusplus/go-qr-code/writer"
)

func main() {
	svgWriter := writer.NewSVGWriter()
	qr := qrcode.New(
		"Life is too short to be generating QR codes",
		qrcode.WithEncoding(encoding.New("ISO-8859-1")),
	)

	qrLogo := logo.New(
		filepath.Join("writer", "testdata", "logo.svg"),
		logo.WithResizeToWidth(48),
		logo.WithResizeToHeight(48),
	)

	result, err := svgWriter.Write(qr, qrLogo, nil, nil)
	if err != nil {
		log.Fatal(err)
	}

	if err := result.SaveToFile("qrcode.svg"); err != nil {
		log.Fatal(err)
	}
}
```

## Result handling

```go
mimeType := result.MimeType()
payload := result.Bytes()
text := result.String()
dataURI := result.DataURI()
```

`SaveToFile` creates parent directories automatically, so nested output paths work without a separate `os.MkdirAll`.

## Supported encodings and ECI

Supported public encodings currently include:

- `UTF-8`
- `ISO-8859-1` through `ISO-8859-16`
- `Shift_JIS`
- `windows-1250`, `windows-1251`, `windows-1252`, `windows-1256`
- `UTF-16BE`
- `US-ASCII`
- `Big5`, `GB18030`, `EUC-KR`

Encoding names are normalized to canonical values. Non-UTF-8 QR generation uses a charset-aware QR backend and emits QR ECI metadata for the supported non-UTF-8 path, so decode validation stays semantically aligned with the requested text.

## Supported writers

- `PNG`: raster output with validation, labels, and raster logo overlay.
- `GIF`: raster output with the shared image pipeline.
- `WebP`: raster output using a pure-Go WebP encoder.
- `SVG`: vector output plus raster or SVG logo embedding.
- `PDF`: QR modules drawn as filled rectangles in a PDF page.
- `EPS`: QR modules serialized as PostScript rectangles.
- `Binary`: deterministic row-major `0`/`1` byte matrix payload.
- `Console`: deterministic text rendering with Unicode block characters.

## Writer scope limits

- Raster writers (`PNG`, `GIF`, `WebP`) support labels and raster logos, but explicitly reject SVG logos.
- `SVG` accepts SVG logos only when both width and height are set explicitly.
- `SVG` rejects punchout background for SVG logos.
- `PDF`, `EPS`, `Binary`, and `Console` focus on matrix output and currently do not provide the PNG-style raster composition feature set.

## Bundled assets

- Bundled label fonts live under `label/font/assets/`.
- Writer fixtures and sample logos live under `writer/testdata/`.
- The repository no longer depends on embedded upstream mirror trees under `github.com/`.

## Verification

Current verification baseline:

```bash
go test -count=1 ./...
go build ./...
```
