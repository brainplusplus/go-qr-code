# Codebase

## Root

- `go.mod`: module definition plus external dependencies for QR encoding, PDF output, and WebP output.
- `qrcode.go`: root QR model, defaults, enums, and option helpers.
- `qrcode_test.go`: root QR defaults, option overrides, and encoding normalization coverage.
- `README.md`: public usage and capability guide.
- `architecture.md`: current architecture and writer-family overview.
- `codebase.md`: this file.

## Public packages

- `builder/builder.go`: builder state, option helpers, fluent facade, and build orchestration.
- `builder/builder_test.go`: builder flow, override coverage, and fluent logo/color parity tests.
- `color/color.go`: color value object and image conversion helpers.
- `encoding/encoding.go`: canonical encoding metadata, validation, ECI hints, and charset encoding helpers.
- `label/`: label value object, alignment enum, margin helpers, and bundled font loaders.
- `logo/logo.go`: logo value object and resize/punchout options.
- `logo/svg.go`: SVG logo format detection.
- `matrix/matrix.go`: QR matrix sizing and rounding logic.
- `matrix/factory.go`: QR matrix creation from the charset-aware encoder backend.
- `matrix/factory_encoding_test.go`: non-UTF-8 factory coverage.

## Internal packages

- `internal/qrencode/encoder.go`: charset-aware QR encoding adapter used by `matrix.Factory` for ECI-capable generation.

## Writer package

- `writer/writer.go`: writer interfaces.
- `writer/errors.go`: shared writer errors.
- `writer/raster.go`: shared raster rendering pipeline.
- `writer/vector.go`: shared vector-cell helpers.
- `writer/text.go`: shared matrix-to-text serialization helpers.
- `writer/png_writer.go`: PNG writer plus validation.
- `writer/svg_writer.go`: SVG writer and SVG logo rules.
- `writer/gif_writer.go`: GIF writer.
- `writer/webp_writer.go`: WebP writer.
- `writer/eps_writer.go`: EPS writer.
- `writer/pdf_writer.go`: PDF writer.
- `writer/binary_writer.go`: binary matrix writer.
- `writer/console_writer.go`: console text writer.

## Writer results

- `writer/result/result.go`: shared result interface, base result behavior, and PNG result.
- `writer/result/svg_result.go`: SVG result.
- `writer/result/gif_result.go`: GIF result.
- `writer/result/webp_result.go`: WebP result.
- `writer/result/pdf_result.go`: PDF result.
- `writer/result/eps_result.go`: EPS result.
- `writer/result/binary_result.go`: binary result.
- `writer/result/console_result.go`: console result.

## Tests and assets

- `writer/png_writer_test.go`: PNG generation, validation, save, encoding, label, and raster logo coverage.
- `writer/encoding_roundtrip_test.go`: semantic charset round-trip and byte-segment/ECI coverage.
- `writer/shared_test.go`: shared result MIME/data/save coverage.
- `writer/svg_writer_test.go`: SVG writer and SVG logo rule coverage.
- `writer/gif_writer_test.go`: GIF writer coverage.
- `writer/webp_writer_test.go`: WebP writer coverage.
- `writer/binary_writer_test.go`: binary writer determinism coverage.
- `writer/console_writer_test.go`: console writer text rendering coverage.
- `writer/eps_writer_test.go`: EPS payload coverage.
- `writer/pdf_writer_test.go`: PDF payload coverage.
- `writer/testdata/`: project-owned PNG and SVG logo fixtures.
- `label/font/assets/`: project-owned bundled font assets.

## Planning docs

- `docs/plans/2026-03-10-parity-completion-design.md`: parity completion design.
- `docs/plans/2026-03-10-parity-completion-implementation.md`: parity completion implementation plan.
