# Remaining Parity Completion Design

**Date:** 2026-03-10

**Compatibility Target:** Hybrid compatibility

**Goal:** Complete the remaining high-value parity work for `github.com/brainplusplus/go-qr-code` so it preserves the user's real legacy-style usage, while aligning new API surface and documentation with current upstream `endroid/qr-code` where that does not conflict.

## Context

The current Go port already ships a working PNG-focused baseline with:

- the root QR model and upstream-like enums
- an option-based builder plus a fluent facade
- PNG writing and validation
- bundled OpenSans/NotoSans font helpers
- nested-path `SaveToFile(...)`

The remaining requested work is broader:

- full encoding/ECI parity instead of UTF-8-only generation
- additional writers: SVG, WebP, PDF, GIF, EPS, binary, and console
- broader fluent builder/logo/color parity
- SVG logo parity
- cleanup of in-repo upstream/reference clones under `github.com/`

The user explicitly chose **hybrid compatibility** as the priority: keep their real-world usage working first, but align new APIs and docs with current upstream where possible.

## Recommended Approach

Use a staged hybrid-parity implementation.

This means:

1. Preserve the current PNG path and the legacy-friendly fluent builder style already established in the repo.
2. Fix core compatibility gaps that would otherwise force rework later, especially encoding/ECI and writer-family boundaries.
3. Add new writers in a deliberate order, grouped by shared rendering strategy.
4. Remove repository noise only after first-party code and tests no longer depend on mirrored upstream/reference trees.

This approach is preferred over breadth-first writer expansion because SVG logo behaviour, encoding/ECI semantics, and shared writer abstractions all affect downstream writer design.

## Architecture

### 1. Builder and public API

Keep the current builder state model and both entry styles:

- `builder.New(...)`
- `builder.Create().Writer(...).Data(...).Build()`

Extend that same state object with the missing fluent setters for common parity scenarios, especially:

- foreground/background color setters
- logo path/resize/punchout setters
- any other high-value builder fields already supported internally but not exposed fluently

Do not replace the current builder core. The fluent API remains a thin facade over the same configuration state and build path.

Do not force a Symfony-style registry/factory subsystem unless a real Go use case emerges. Registry support is lower priority than QR generation parity.

### 2. Encoding and ECI

Treat encoding/ECI as a core matrix-generation concern, not a writer concern.

The current hard gate in `matrix/factory.go` that rejects non-UTF-8 input must be replaced with a real encoding compatibility pipeline.

The public `encoding.Encoding` type should evolve from a simple string wrapper into a compatibility layer that:

- validates supported encodings
- preserves UTF-8 as the default
- supports practical scanner-friendly legacy encodings such as ISO-8859-1
- emits ECI only when needed

Writers must remain consumers of the generated matrix/output metadata rather than deciding encoding policy themselves.

If full parity requires extending the encoder backend, the public API should still be kept stable and the backend work should be explicit rather than hidden behind silent behavioural differences.

### 3. Writer families

Split writer implementations into families based on output strategy.

#### Raster writers

- PNG
- WebP
- GIF

These should reuse shared raster composition logic where possible:

- matrix painting
- foreground/background colour handling
- label rendering
- raster logo composition

#### Vector / structured writers

- SVG
- EPS
- PDF

These should render from the same `matrix.Matrix` but use format-specific serialization rules. Label and logo support should be implemented only where it fits the output model and should be documented clearly where the scope differs.

#### Matrix / text writers

- Binary
- Console

These should provide compact, deterministic output driven directly by the matrix without raster composition.

### 4. SVG logo behaviour

SVG logo parity must be modelled explicitly rather than treated like raster logo support.

Hybrid target for SVG logo rules:

- SVG logos are accepted in the SVG writer
- SVG logos are not silently treated as raster logos in GD/raster-style writers
- SVG logo dimensions must be explicit where required
- SVG logo punchout background must be rejected where upstream rejects it

This means SVG logo behaviour needs dedicated parsing/validation tests and explicit writer-specific constraints.

### 5. Repository cleanup

Cleanup is part of the completion work, but only after first-party code and tests are independent from the embedded mirror/reference trees.

Final cleanup target:

- remove `github.com/qr-code`
- remove `github.com/zxinggo-ericlevine`
- remove `github.com/gozxing-makiuchi`

Replace them with:

- project-owned `testdata`
- bundled assets actually needed by the library
- documentation pointing to upstream URLs instead of bundling full clones in-tree

## Compatibility Scope

### Preserve legacy-friendly behaviour

The Go port should continue to support the user's real usage style represented by `sprints/1/10/fix-1-1.md`, especially:

- fluent chained builder configuration
- `Encoding("UTF-8")`
- `PngWriter`
- label text/font/alignment
- nested-path file saving

### Align new behaviour with current upstream where practical

Newly added capabilities should follow the current upstream structure and writer-specific rules where they do not break the real user flow.

That applies especially to:

- writer option naming
- SVG writer semantics
- logo handling constraints
- encoding/ECI guidance and defaults

### Writer-specific compatibility promises

- `PNG`, `WebP`, and `GIF`: raster composition with labels and raster logos
- `SVG`: vector output, SVG-logo support, and explicit restrictions around punchout behaviour
- `Binary` and `Console`: matrix/text-focused output
- `EPS` and `PDF`: vector/document outputs with clearly documented scope limits where exact parity is not practical

## Testing Strategy

Every parity slice follows TDD.

### Encoding / ECI tests

- add failing tests for non-UTF-8 generation that should succeed
- add round-trip validation for representative encodings
- verify compact/default behaviour when ECI is not needed
- verify explicit ECI behaviour where it is needed

### Writer tests

- structural or golden tests per writer format
- option coverage for each writer's public options
- format-specific MIME / payload checks
- regression tests for shared sizing, margins, colours, labels, and logos where applicable

### SVG logo tests

- SVG logo accepted by SVG writer
- missing required SVG dimensions rejected
- SVG punchout rejection where upstream rejects it
- raster writers reject unsupported SVG-logo flows where appropriate

### Cleanup verification

- targeted searches proving first-party code/tests/docs no longer depend on `github.com/*` mirror paths
- full test/build run after the mirror trees are removed

## Implementation Order

1. Encoding/ECI core
2. Shared writer infrastructure split into raster/vector/text families
3. SVG writer and SVG logo rules
4. WebP and GIF writers
5. Binary and Console writers
6. EPS and PDF writers
7. Builder fluent parity completion for logo/color surface
8. Broad repo cleanup of embedded reference clones
9. Documentation refresh and final verification

## Verification Bar

After each major slice:

- run targeted tests first
- run `go test -count=1 ./...`
- run `go build ./...`

Before calling the whole project completion done:

- verify all requested writers are present and documented
- verify encoding/ECI no longer hard-fails non-UTF-8 by default where parity requires support
- verify first-party code/tests/docs no longer depend on embedded `github.com/*` mirror trees
- verify docs (`README.md`, `architecture.md`, `codebase.md`) match the final implementation

## Risks and Guardrails

- Full ECI parity may require deeper backend work than the current `zxinggo` path exposes; keep the public API stable even if the backend needs extension.
- Writer breadth should not dilute compatibility semantics; SVG and encoding rules must be correct before breadth becomes the priority.
- Cleanup must not happen before fixtures, assets, and references are internalized, otherwise tests and docs will break.
- Keep the current working PNG path intact while expanding capability.

## Out of Scope for This Design

- Symfony-specific integrations and DI container features from the PHP ecosystem
- git commits or pushes
- broad API redesign unrelated to parity completion
