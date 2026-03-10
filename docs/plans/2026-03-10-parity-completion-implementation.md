# Remaining Parity Completion Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Complete the remaining parity backlog for `github.com/brainplusplus/go-qr-code` with hybrid compatibility: preserve the real legacy-style usage flow while aligning new APIs and behaviour with current upstream `endroid/qr-code` where it does not conflict.

**Architecture:** Keep the existing Go package boundaries and builder core, but expand them in layers. First remove the UTF-8-only hard stop by implementing real encoding/ECI support in the matrix-generation path. Then add shared writer infrastructure split into raster, vector, and text families so new writers reuse a common matrix model. Finally complete fluent builder parity, clean the repo of embedded mirror trees, and refresh docs after all features are verified.

**Tech Stack:** Go 1.24, `github.com/ericlevine/zxinggo` (with local extension if needed for QR ECI), Go stdlib image encoders, `golang.org/x/image`, SVG/XML generation in-project, `phpdave11/gofpdf` or equivalent for PDF if needed.

---

### Task 1: Encoding Surface and Failing ECI Tests

**Files:**
- Modify: `encoding/encoding.go`
- Modify: `qrcode.go`
- Modify: `qrcode_test.go`
- Modify: `matrix/factory.go`
- Create: `matrix/factory_encoding_test.go`
- Create: `writer/encoding_roundtrip_test.go`

**Step 1: Write the failing tests for non-UTF-8 generation and round-trip decoding**

```go
func TestFactorySupportsISO88591Encoding(t *testing.T) {
	qr := qrcode.New("Héllo", qrcode.WithEncoding(encoding.New("ISO-8859-1")))
	_, err := matrix.NewFactory().Create(qr)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
}

func TestPNGWriterRoundTripsISO88591Data(t *testing.T) {
	qr := qrcode.New("Héllo", qrcode.WithEncoding(encoding.New("ISO-8859-1")))
	result, err := writer.NewPNGWriter().Write(qr, nil, nil, nil)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if err := writer.NewPNGWriter().ValidateResult(result, qr.Data()); err != nil {
		t.Fatalf("validate failed: %v", err)
	}
}
```

**Step 2: Run the targeted tests to confirm the current UTF-8-only failure**

Run: `go test -count=1 ./matrix ./writer -run "Encoding|ISO88591|RoundTrip"`
Expected: FAIL with the current `unsupported encoding` path from `matrix/factory.go`

Acceptance note: the parity target here is semantic character equivalence after decode, not preservation of Go source-literal byte escapes. The decoded text must equal the intended Unicode string value for the requested charset sample.

**Step 3: Implement the public encoding compatibility layer**

Add concrete behaviour in `encoding/encoding.go` for:

- normalization/canonical names
- validation for supported encodings
- helpers that tell the encoder whether ECI is required
- mapping to Go charset encoders and QR ECI identifiers where supported

Also update `qrcode.go` so the QR model holds validated encoding metadata instead of a raw unchecked string wrapper.

**Step 4: Re-run the targeted tests and keep iterating until the API-level encoding tests pass**

Run: `go test -count=1 ./matrix ./writer -run "Encoding|ISO88591|RoundTrip"`
Expected: PASS for the public encoding-layer tests, or fail only in deeper encoder tests that Task 2 will address.

### Task 2: QR Encoder ECI Support in the Matrix Factory Path

**Files:**
- Modify: `matrix/factory.go`
- Modify: `go.mod`
- Modify: `go.sum`
- Create or modify: `internal/zxinggo/...` or a project-owned adapter package if a local extension layer is needed
- Create: `matrix/factory_eci_test.go`
- Modify: `writer/png_writer_test.go`

**Step 1: Write the failing tests that require actual encoder ECI behaviour**

```go
func TestFactoryEncodesISO88591WithECIWhenRequired(t *testing.T) {
	qr := qrcode.New("Olá", qrcode.WithEncoding(encoding.New("ISO-8859-1")))
	m, err := matrix.NewFactory().Create(qr)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if m == nil {
		t.Fatal("expected matrix")
	}
}
```

**Step 2: Run the tests and capture the exact encoder limitation**

Run: `go test -count=1 ./matrix ./writer -run "ECI|ISO88591"`
Expected: FAIL because the current `zxinggo` QR encode path ignores charset/ECI for generation

**Step 3: Implement the minimal backend extension needed for QR encode parity**

Do one of these, with preference in this order:

1. Extend the current `zxinggo` encode path via a project-owned adapter/fork layer that:
   - accepts character set hints
   - converts bytes with the requested charset
   - inserts ECI segments when required
2. If that is not practical without destabilizing the repo, vendor the minimal QR encoder slice needed inside a clearly named internal package and document why.

Do not change the public API to expose backend-specific details.

**Step 4: Re-run the targeted ECI tests until they pass**

Run: `go test -count=1 ./matrix ./writer -run "ECI|ISO88591|RoundTrip"`
Expected: PASS

### Task 3: Shared Writer Infrastructure for Raster, Vector, and Text Outputs

**Files:**
- Modify: `writer/writer.go`
- Modify: `writer/errors.go`
- Modify: `writer/result/result.go`
- Create: `writer/raster.go`
- Create: `writer/vector.go`
- Create: `writer/text.go`
- Create: `writer/result/svg_result.go`
- Create: `writer/result/gif_result.go`
- Create: `writer/result/webp_result.go`
- Create: `writer/result/pdf_result.go`
- Create: `writer/result/eps_result.go`
- Create: `writer/result/binary_result.go`
- Create: `writer/result/console_result.go`
- Create: `writer/shared_test.go`

**Step 1: Write failing tests around shared result behaviour and family-specific helpers**

```go
func TestTextAndVectorResultsExposeMimeTypesAndBytes(t *testing.T) {
	// instantiate minimal results once types exist
}
```

**Step 2: Run the targeted tests to confirm missing shared infrastructure**

Run: `go test -count=1 ./writer/... -run "Result|Mime|Shared"`
Expected: FAIL with missing types/helpers

**Step 3: Implement shared helpers without changing the existing PNG public surface**

Create reusable building blocks for:

- raster image composition
- vector serialization from matrix cells
- text/matrix serialization
- common MIME/type handling and `SaveToFile`

**Step 4: Re-run the targeted writer infrastructure tests**

Run: `go test -count=1 ./writer/... -run "Result|Mime|Shared"`
Expected: PASS

### Task 4: SVG Writer and SVG Logo Parity

**Files:**
- Create: `writer/svg_writer.go`
- Create: `writer/svg_writer_test.go`
- Create: `writer/testdata/logo.svg`
- Modify: `logo/logo.go`
- Create or modify: `logo/svg.go`
- Modify: `README.md`
- Modify: `architecture.md`
- Modify: `codebase.md`

**Step 1: Write the failing SVG behaviour tests first**

```go
func TestSVGWriterAcceptsSVGLogoWithExplicitDimensions(t *testing.T) {}

func TestSVGWriterRejectsPunchoutBackgroundForSVGLogo(t *testing.T) {}

func TestRasterWriterRejectsSVGLogo(t *testing.T) {}
```

**Step 2: Run the SVG-focused tests and confirm the failure reason**

Run: `go test -count=1 ./writer/... -run "SVG|Logo"`
Expected: FAIL because `SVGWriter` and SVG-logo rules do not exist yet

**Step 3: Implement the SVG writer and SVG-logo constraints**

Implement:

- matrix-to-SVG serialization
- explicit writer options aligned with upstream as far as practical
- SVG logo embedding with required dimensions
- explicit rejection of SVG-logo punchout in SVG mode
- explicit rejection of SVG logos in raster writers where unsupported

**Step 4: Re-run the SVG-focused tests until they pass**

Run: `go test -count=1 ./writer/... -run "SVG|Logo"`
Expected: PASS

### Task 5: GIF and WebP Writers

**Files:**
- Create: `writer/gif_writer.go`
- Create: `writer/gif_writer_test.go`
- Create: `writer/webp_writer.go`
- Create: `writer/webp_writer_test.go`
- Modify: `go.mod`
- Modify: `go.sum`
- Modify: `README.md`

**Step 1: Write failing tests for GIF and WebP output**

```go
func TestGIFWriterProducesValidGIF(t *testing.T) {}

func TestWebPWriterProducesValidWebP(t *testing.T) {}
```

**Step 2: Run the format-specific tests**

Run: `go test -count=1 ./writer/... -run "GIF|WebP"`
Expected: FAIL with missing writer types

**Step 3: Implement the minimal writers on top of shared raster infrastructure**

- GIF should reuse raster composition and stdlib GIF encoding
- WebP should use the narrowest practical dependency and document portability/build implications if any

**Step 4: Re-run the targeted writer tests**

Run: `go test -count=1 ./writer/... -run "GIF|WebP"`
Expected: PASS

### Task 6: Binary and Console Writers

**Files:**
- Create: `writer/binary_writer.go`
- Create: `writer/binary_writer_test.go`
- Create: `writer/console_writer.go`
- Create: `writer/console_writer_test.go`
- Modify: `README.md`
- Modify: `codebase.md`

**Step 1: Write the failing tests for matrix/text output**

```go
func TestBinaryWriterSerializesMatrixDeterministically(t *testing.T) {}

func TestConsoleWriterRendersTextOutput(t *testing.T) {}
```

**Step 2: Run the targeted tests to confirm missing implementations**

Run: `go test -count=1 ./writer/... -run "Binary|Console"`
Expected: FAIL

**Step 3: Implement the writers from the shared matrix/text layer**

Ensure output is deterministic and documented; avoid coupling them to raster-only behaviour.

**Step 4: Re-run the targeted tests**

Run: `go test -count=1 ./writer/... -run "Binary|Console"`
Expected: PASS

### Task 7: EPS and PDF Writers

**Files:**
- Create: `writer/eps_writer.go`
- Create: `writer/eps_writer_test.go`
- Create: `writer/pdf_writer.go`
- Create: `writer/pdf_writer_test.go`
- Modify: `go.mod`
- Modify: `go.sum`
- Modify: `README.md`
- Modify: `architecture.md`

**Step 1: Write the failing tests for EPS and PDF output**

```go
func TestEPSWriterProducesEPSPayload(t *testing.T) {}

func TestPDFWriterProducesPDFPayload(t *testing.T) {}
```

**Step 2: Run the targeted tests and verify the absence of these writers**

Run: `go test -count=1 ./writer/... -run "EPS|PDF"`
Expected: FAIL

**Step 3: Implement the writers with documented scope limits**

- EPS can be project-owned PostScript serialization from matrix cells
- PDF can use a focused dependency like `gofpdf` and draw modules as filled rectangles

**Step 4: Re-run the targeted tests**

Run: `go test -count=1 ./writer/... -run "EPS|PDF"`
Expected: PASS

### Task 8: Fluent Builder Completion for Logo and Color Parity

**Files:**
- Modify: `builder/builder.go`
- Modify: `builder/builder_test.go`
- Modify: `README.md`
- Modify: `architecture.md`

**Step 1: Write the failing fluent-builder tests first**

```go
func TestBuilderSupportsFluentLogoAndColorConfiguration(t *testing.T) {
	_, err := builder.Create().
		ForegroundColor(color.New(1, 2, 3)).
		BackgroundColor(color.New(250, 251, 252)).
		LogoPath("writer/testdata/bender.png").
		LogoResizeToWidth(40).
		LogoPunchoutBackground(true).
		Data("QR Code").
		Build()
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}
}
```

**Step 2: Run the targeted tests**

Run: `go test -count=1 ./builder -run "Fluent|Logo|Color"`
Expected: FAIL with missing fluent methods

**Step 3: Add only the missing high-value fluent setters**

Keep the existing builder core. Do not introduce a registry/factory layer unless a test or accepted design requirement needs it.

Required fluent method checklist for this task:

- `ForegroundColor(*color.Color)`
- `BackgroundColor(*color.Color)`
- `LabelMargin(*margin.Margin)`
- `LabelTextColor(*color.Color)`
- `LogoPath(string)`
- `LogoResizeToWidth(int)`
- `LogoResizeToHeight(int)`
- `LogoPunchoutBackground(bool)`

**Step 4: Re-run the targeted builder tests**

Run: `go test -count=1 ./builder -run "Fluent|Logo|Color"`
Expected: PASS

### Task 9: Broad Repo Cleanup of Embedded Reference Clones

**Files:**
- Delete or move out: `github.com/qr-code/**`
- Delete or move out: `github.com/zxinggo-ericlevine/**`
- Delete or move out: `github.com/gozxing-makiuchi/**`
- Modify: `README.md`
- Modify: `architecture.md`
- Modify: `codebase.md`
- Create or expand: `writer/testdata/**`, `label/font/assets/**`, and other project-owned assets as needed

**Step 1: Write a failing verification check that proves first-party code/docs still reference embedded mirrors**

Run: `grep -R -n -E "github\.com/(qr-code|zxinggo-ericlevine|gozxing-makiuchi)" README.md architecture.md codebase.md builder writer matrix label logo`
Expected: any first-party dependency/reference that should be removed is visible

**Step 2: Remove or relocate the mirror trees only after first-party fixtures/assets are internalized**

Keep only first-party assets and documentation links to upstream repositories.

**Step 3: Re-run the dependency/reference proof**

Run: `grep -R -n -E "github\.com/(qr-code|zxinggo-ericlevine|gozxing-makiuchi)" README.md architecture.md codebase.md builder writer matrix label logo`
Expected: no first-party code/docs depend on embedded mirror trees

**Step 4: Verify the repo still builds and tests without the mirror trees**

Run: `go test -count=1 ./... && go build ./...`
Expected: PASS

### Task 10: Final Documentation and Full Verification

**Files:**
- Modify: `README.md`
- Modify: `architecture.md`
- Modify: `codebase.md`

**Step 1: Update docs to match the delivered feature set exactly**

Document:

- supported encodings and ECI behaviour
- supported writers and their scope limits
- SVG logo rules
- fluent builder capabilities
- cleanup outcome and where testdata/assets now live

**Step 2: Run the full test suite uncached**

Run: `go test -count=1 ./...`
Expected: PASS

**Step 3: Run the full build**

Run: `go build ./...`
Expected: PASS

**Step 4: Run final parity-focused spot checks**

Run: `go test -count=1 ./... -run "ECI|SVG|WebP|GIF|EPS|PDF|Binary|Console|Fluent"`
Expected: PASS

**Step 5: Verify diagnostics and workspace hygiene**

Run LSP diagnostics on modified Go files.
Expected: no file-level code errors.
