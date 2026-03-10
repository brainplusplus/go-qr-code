# Sprint 1 Initial Library Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a first usable Go QR code library at `github.com/brainplusplus/go-qr-code` that mirrors the upstream endroid QR code library's core API shape and usage style, including builder flow, direct writer flow, result handling, and PNG output.

**Architecture:** Use a small public API that mirrors upstream package boundaries (`builder`, `encoding`, `color`, `label`, `logo`, `writer`, `writer/result`) while keeping the root `qrcode` package for QR model types and enums. Generate QR matrices with `github.com/ericlevine/zxinggo` and render PNG output in our own writer so we can preserve upstream-like size, margin, round-block-size, result, logo, and label behavior as closely as practical in sprint 1.

**Tech Stack:** Go 1.24, `github.com/ericlevine/zxinggo`, `golang.org/x/image/font`, standard library image packages

---

### Task 1: Bootstrap module and core public model

**Files:**
- Create: `go.mod`
- Create: `qrcode.go`
- Create: `encoding/encoding.go`
- Create: `color/color.go`
- Create: `label/alignment.go`
- Create: `label/label.go`
- Create: `label/font/font.go`
- Create: `label/margin/margin.go`
- Create: `logo/logo.go`
- Test: `qrcode_test.go`

**Step 1: Write the failing test**

```go
func TestQRCodeDefaultsMatchSprintOneBaseline(t *testing.T) {
    qr := qrcode.New("Data")

    if qr.Data() != "Data" {
        t.Fatalf("unexpected data: %q", qr.Data())
    }
    if qr.Size() != 300 || qr.Margin() != 10 {
        t.Fatalf("unexpected dimensions: size=%d margin=%d", qr.Size(), qr.Margin())
    }
    if qr.ErrorCorrectionLevel() != qrcode.ErrorCorrectionLevelLow {
        t.Fatalf("unexpected level: %v", qr.ErrorCorrectionLevel())
    }
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL because `qrcode.New` and related types do not exist yet.

**Step 3: Write minimal implementation**

```go
func New(data string, opts ...Option) *QRCode {
    qr := &QRCode{data: data, encoding: encoding.New("UTF-8"), errorCorrectionLevel: ErrorCorrectionLevelLow, size: 300, margin: 10, roundBlockSizeMode: RoundBlockSizeModeMargin, foregroundColor: color.New(0, 0, 0), backgroundColor: color.New(255, 255, 255)}
    for _, opt := range opts {
        opt(qr)
    }
    return qr
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS for `TestQRCodeDefaultsMatchSprintOneBaseline`.

**Step 5: Commit**

Skip commit in this sprint execution because the user explicitly requested no commits.

### Task 2: Add matrix abstraction and PNG result contract

**Files:**
- Create: `matrix/matrix.go`
- Create: `matrix/factory.go`
- Create: `writer/result/result.go`
- Create: `writer/result/png_result.go`
- Test: `writer/result/result_test.go`

**Step 1: Write the failing test**

```go
func TestResultDataURIAndSaveToFile(t *testing.T) {
    r := result.NewPNG(matrix.New([][]bool{{true}}, 300, 10, qrcode.RoundBlockSizeModeMargin), []byte("png-bytes"))

    if got := r.DataURI(); !strings.HasPrefix(got, "data:image/png;base64,") {
        t.Fatalf("unexpected data uri: %s", got)
    }
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./writer/result ./...`
Expected: FAIL because matrix/result packages do not exist yet.

**Step 3: Write minimal implementation**

```go
type Result interface {
    Matrix() *matrix.Matrix
    Bytes() []byte
    String() string
    DataURI() string
    SaveToFile(path string) error
    MimeType() string
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./writer/result ./...`
Expected: PASS.

**Step 5: Commit**

Skip commit in this sprint execution because the user explicitly requested no commits.

### Task 3: Add PNG writer with end-to-end QR generation

**Files:**
- Create: `writer/writer.go`
- Create: `writer/png_writer.go`
- Create: `writer/errors.go`
- Create: `internal/render/png.go`
- Test: `writer/png_writer_test.go`

**Step 1: Write the failing test**

```go
func TestPNGWriterProducesUsablePNG(t *testing.T) {
    qr := qrcode.New("QR Code")
    w := writer.NewPNGWriter()

    result, err := w.Write(qr, nil, nil, nil)
    if err != nil {
        t.Fatalf("write failed: %v", err)
    }

    img, err := png.Decode(bytes.NewReader(result.Bytes()))
    if err != nil {
        t.Fatalf("decode failed: %v", err)
    }

    if img.Bounds().Dx() != 320 || img.Bounds().Dy() != 320 {
        t.Fatalf("unexpected size: %v", img.Bounds())
    }
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./writer -run TestPNGWriterProducesUsablePNG -v`
Expected: FAIL because the writer implementation does not exist yet.

**Step 3: Write minimal implementation**

```go
func (w *PNGWriter) Write(qr *qrcode.QRCode, logo *logo.Logo, label *label.Label, options map[string]any) (result.Result, error) {
    m, err := matrix.NewFactory().Create(qr)
    if err != nil {
        return nil, err
    }
    return writePNG(m, qr, logo, label, options)
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./writer -run TestPNGWriterProducesUsablePNG -v`
Expected: PASS.

**Step 5: Commit**

Skip commit in this sprint execution because the user explicitly requested no commits.

### Task 4: Add validating writer path, label/logo support, and builder flow

**Files:**
- Create: `builder/builder.go`
- Modify: `writer/png_writer.go`
- Test: `builder/builder_test.go`
- Test: `writer/png_writer_test.go`

**Step 1: Write the failing test**

```go
func TestBuilderMirrorsUpstreamPNGFlow(t *testing.T) {
    b := builder.New(
        builder.WithWriter(writer.NewPNGWriter()),
        builder.WithData("Custom QR code contents"),
        builder.WithEncoding(encoding.New("UTF-8")),
        builder.WithErrorCorrectionLevel(qrcode.ErrorCorrectionLevelHigh),
        builder.WithSize(300),
        builder.WithMargin(10),
        builder.WithRoundBlockSizeMode(qrcode.RoundBlockSizeModeMargin),
        builder.WithLabelText("This is the label"),
    )

    r, err := b.Build()
    if err != nil {
        t.Fatalf("build failed: %v", err)
    }
    if r.MimeType() != "image/png" {
        t.Fatalf("unexpected mime type: %s", r.MimeType())
    }
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./builder ./writer -run TestBuilderMirrorsUpstreamPNGFlow -v`
Expected: FAIL because the builder flow and validation hooks do not exist yet.

**Step 3: Write minimal implementation**

```go
func (b *Builder) Build(opts ...Option) (result.Result, error) {
    cfg := b.clone()
    for _, opt := range opts {
        opt(cfg)
    }
    qr := qrcode.New(cfg.data, cfg.qrOptions()...)
    return cfg.writer.Write(qr, cfg.logo(), cfg.label(), cfg.writerOptions)
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./builder ./writer -run TestBuilderMirrorsUpstreamPNGFlow -v`
Expected: PASS.

**Step 5: Commit**

Skip commit in this sprint execution because the user explicitly requested no commits.

### Task 5: Final verification and docs

**Files:**
- Create: `README.md`
- Create: `architecture.md`
- Create: `codebase.md`
- Modify: `.gitignore` only if needed
- Modify: `.env.example` only if needed

**Step 1: Write/update documentation**

Document the module layout, upstream parity goals, supported sprint-1 features, deferred items, and verification commands.

**Step 2: Run verification**

Run: `go test ./... && go test -run TestPNGWriterProducesUsablePNG ./writer -v && go build ./...`
Expected: PASS with zero failing tests.

**Step 3: Run diagnostics**

Run LSP diagnostics on every changed Go file and fix all reported issues.

**Step 4: Confirm deferred items are documented**

Explicitly call out any sprint-1 gaps such as non-PNG writers, SVG logo support, or any upstream behavior kept for later.

**Step 5: Commit**

Skip commit in this sprint execution because the user explicitly requested no commits.
