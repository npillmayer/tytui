# Integration demos

`tytui/demo` is the playground for runnable examples connecting the typesetting
modules. Keep orchestration, fixtures and inspection tools here; reusable layout,
typography and rendering algorithms belong in their owning libraries. The
headless functions are usable without starting the TUI.

## Two-page PDF

From the **tytui module directory**, using Go 1.27.4 or newer:

```sh
go run ./demo/cmd/two-page-pdf
```

This writes `output/pdf/two-page-demo.pdf` and reports the selected page, glyph,
atomic-box and continued-fragment counts. The default explicit font is
`../opentype/testdata/fonts/GentiumPlus-R.ttf`. All local replacements in
`go.mod`, including `../pagelayout` and `../docrender`, must be available.
No system or network font discovery, substitution or fallback is performed.

To choose paths explicitly:

```sh
go run ./demo/cmd/two-page-pdf -o /tmp/two-page.pdf \
  -font ../opentype/testdata/fonts/GentiumPlus-R.ttf
```

Paths are relative to the current working directory. The fixture is tuned for
Gentium Plus Regular. A different font can change pagination; a result other
than exactly two complete selected pages is reported as an error.

The library entry point is:

```go
data, summary, err := demo.TwoPagePDF(ctx, fontFile)
```

It returns complete PDF bytes on success and leaves destination I/O to the
caller. The command writes a temporary file beside the destination and renames
it only after completion, preserving existing output on preparation, layout,
painting or writing failure. Ctrl+C cancels at the pipeline's supported
cancellation boundaries.

## What the example exercises

The embedded [source](testdata/two-page.html) and
[page template](testdata/two-page-template.html) supply the entire layout.
An authored `break-before:page` starts the second section. Pagelayout still
selects the actual pages, fragments and continuations; there is no manual
slicing or row placement in the renderer.

The pages contain:

- A page background, a bordered main receiver with a nonzero origin and padding,
  and an unused receiver painted as a small accent rule.
- One enclosing box continued across both pages, with fragment-specific edges.
- An inline-block containing its own paragraphs and an empty inline box.
- Different type sizes, ligatures and foreground color in ordinary paragraphs.

The wiring in [pdf.go](pdf.go) follows the existing boundaries:

1. `pagelayout/content` and `template` load the HTML/CSS.
2. `pagelayout/preparation/typography` uses explicitly loaded OpenType services.
3. `pagelayout.Pagination` selects complete output; the preparation session
   closes before selected sequences are delivered with `Shipout`.
4. `pagelayout/paint/typography.WalkPage` combines box traversal with
   `FragmentResult` glyph ranges and the existing atomic anchors.
5. `docrender/adapter/pagelayout.PDFDecorations` paints page, frame and box
   decoration. The glyph callback forwards each range and its supplied origin
   directly to `pdf.Page.PaintFragmentGlyphs`.
6. `pdf.Document` serializes the finished pages.

Frame attachment and atomic interior placement belong to the existing
pagelayout traversal. The demo does not add another transform or traversal.
Paragraph shaping, visual order, cluster/style decisions and glyph paint
mapping remain authoritative in khipu/typography. Painting does not extract
glyph outlines, reopen fonts, reshape or remeasure.

The example uses the existing bounded solid-decoration profile. Semantic text
remains deferred: there are no new source-text mappings, `ToUnicode` or
`ActualText` additions, and text extraction is not a validation target.
There is no display-list design or additional CSS paint-order policy here.

## Verification

```sh
go test ./demo/...
go test -race ./demo/...
go build ./...
go vet ./...
```

The integration test parses the generated PDF strictly, checks both page sizes,
frame attachment, page/receiver decoration, positioned glyph counts and selected
atomic/continuation coverage. Failure tests verify cancellation, explicit-font
errors and preservation of an existing output file.

For visual inspection, render both pages with Poppler:

```sh
mkdir -p /tmp/tytui-pdf-preview
pdftoppm -r 110 -png output/pdf/two-page-demo.pdf /tmp/tytui-pdf-preview/page
qpdf --check output/pdf/two-page-demo.pdf
```

Generated PDFs belong under `output/` and are ignored by version control.
