# Architecture

## Goal

Provide an idiomatic Go QR code library whose public surface stays recognizably close to `endroid/qr-code`, while preserving the repo's existing legacy-friendly usage flow and broadening parity around encoding, writers, and fluent configuration.

## High-level design

- `qrcode` remains the root package for the QR model, enums, and option helpers.
- `builder` keeps both entry styles - `builder.New(...)` and `builder.Create()....Build()` - over one shared builder state.
- `encoding` is now a compatibility layer that normalizes supported charset names, validates inputs, exposes ECI metadata, and can encode text for non-UTF-8 backends.
- `matrix` still owns module-matrix creation and size/margin calculations, but now delegates QR payload generation through `internal/qrencode` for charset-aware QR generation.
- `writer` is split conceptually into raster, vector, and text families so new formats reuse common matrix and result infrastructure.
- `writer/result` provides one shared result model plus typed constructors for PNG, SVG, GIF, WebP, PDF, EPS, Binary, and Console outputs.
- `label/font` and `writer/testdata` own first-party fonts and fixtures so tests/docs no longer depend on embedded upstream mirrors.

## Encoding pipeline

1. User code constructs a `qrcode.QRCode` through options, the builder, or direct constructors.
2. `encoding.New(...)` normalizes the requested charset and records whether the value is supported and whether QR ECI should be emitted.
3. `matrix.Factory` calls `internal/qrencode.EncodeModules(...)`.
4. `internal/qrencode` uses a charset-aware QR encoder backend so requested non-UTF-8 encodings can produce QR byte segments plus ECI metadata.
5. `matrix.New(...)` applies upstream-inspired block size and outer-size calculations for `margin`, `enlarge`, `shrink`, and `none` modes.

## Writer families

### Raster writers

- `PNGWriter`
- `GIFWriter`
- `WebPWriter`

These reuse the shared raster pipeline in `writer/raster.go` for matrix painting, label layout, raster logo composition, and size handling.

### Vector / structured writers

- `SVGWriter`
- `EPSWriter`
- `PDFWriter`

These render directly from the shared matrix and current QR colors instead of rasterizing first.

### Text / matrix writers

- `BinaryWriter`
- `ConsoleWriter`

These serialize the matrix deterministically without the raster composition layer.

## Logo behavior

- Raster writers accept raster image logos and reject SVG logos explicitly.
- `SVGWriter` accepts raster logos and SVG logos, but SVG logos must set both width and height explicitly.
- `SVGWriter` rejects punchout background when the logo source is SVG.
- Builder logo methods continue to feed the same shared `logo.Logo` value object used by direct writer calls.

## Validation and verification

- PNG validation uses QR decode round-trips against generated output.
- Charset coverage includes semantic decode checks plus byte-segment/ECI assertions for non-UTF-8 QR payloads.
- Shared writer result types keep `Bytes`, `String`, `DataURI`, `SaveToFile`, `MimeType`, and `Matrix` behavior consistent across formats.

## Current scope limits

- PNG remains the richest feature path for raster composition.
- `PDF`, `EPS`, `Binary`, and `Console` currently focus on matrix output rather than full PNG-style label/logo parity.
- SVG logo handling is explicit and conservative instead of silently rasterizing unsupported flows.
