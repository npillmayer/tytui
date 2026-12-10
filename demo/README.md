# Integration demos

`tytui/demo` is the playground for runnable examples connecting the typesetting
modules. Keep orchestration, fixtures and inspection tools here; reusable layout,
typography and rendering algorithms belong in their owning libraries. The
headless functions are usable without starting the TUI.

## GFM table SVG proof

The [table fixture and evidence](testdata/tables/README.md) connect Goldmark GFM,
styled HTML, `documentlayout`, CSS table layout and real OpenType typography.
From the tytui module directory:

```sh
go run ./demo/cmd/gfm-table-svg -width 460 -out /tmp/table-wide.svg
go run ./demo/cmd/gfm-table-svg -width 300 -out /tmp/table-narrow.svg
```

Both proofs include a styled header, left/center/right cells, wrapping, a local
sized image, empty padded cells and separate borders. The parser drops excess
Markdown cells. The command uses explicit local CSS/font mappings and rejects
raw HTML. This continuous-flow proof does not extend the PDF pagination demo's
content profile.

## PDF demo

From the **tytui module directory**, using Go 1.27.4 or newer:

```sh
go run ./demo/cmd/two-page-pdf
```

This writes `output/pdf/two-page-demo.pdf` and reports the selected page, glyph,
atomic-box and continued-fragment counts. The default explicit font is
`../opentype/testdata/fonts/GentiumPlus-R.ttf`. All local replacements in
`go.mod`, including `../pagelayout` and `../docrender`, must be available.
No system or network font discovery or implicit substitution is performed.
Coverage fallbacks come only from an explicitly supplied font mapping.

A complete [file-based notebook example](testdata/notebook/README.md) supplies
separate HTML, page-template, content CSS, template CSS and font-mapping files:

```sh
go run ./demo/cmd/two-page-pdf \
  -html demo/testdata/notebook/content.html \
  -template demo/testdata/notebook/pages.html \
  -css demo/testdata/notebook/content.css \
  -template-css demo/testdata/notebook/pages.css \
  -fonts demo/testdata/notebook/fonts.yaml \
  -o output/pdf/notebook.pdf
```

It produces two pages and exercises continued boxes, atomic interiors and
explicit Hebrew fallback. The embedded inputs remain unchanged.

A [markerless unordered-list example](testdata/markerless-list.html) exercises
pagelayout's typed list projection, nested indentation, an empty item and retained
text color:

```sh
go run ./demo/cmd/two-page-pdf \
  -html demo/testdata/markerless-list.html \
  -o output/pdf/markerless-list.pdf
```

Each `<ul>` uses authored `list-style:none`; the PDF contains no bullets. The
integration test compares its complete PDF with equivalent ordinary blocks.
A [second fixture](testdata/outside-list.html) supplies outside disc/circle/square
markers, nested defaults, resolved item colors, an empty item and a continued
item in a [small page template](testdata/outside-list-template.html):

```sh
go run ./demo/cmd/two-page-pdf \
  -html demo/testdata/outside-list.html \
  -template demo/testdata/outside-list-template.html \
  -o output/pdf/outside-list.pdf
```

This produces three pages with six retained geometric markers. The long item's
bullet appears only on its first page. Marker size and color come from the source
item; drawing uses no bullet font. `PDFSummary.Markers` counts emitted occurrences.
Background suppression retains them; `TextColor` recolors markers with glyphs.
Inside markers use the same drawing policy with fixed inline advance and baseline
geometry. An empty item has a marker line; a block-first item has a separate
marker-only paragraph. Later lines use the full width, without a hanging indent.
Visible markers require a resolved LTR source item; RTL text within an LTR item
and markerless RTL items remain supported. RTL marker placement is deferred.
This path uses `pagelayout/content`; the older document workbench has not acquired
list support. See [the ownership and sizing contract](../doc/LIST-STYLE.md).

Inside proofs:

```sh
go run ./demo/cmd/two-page-pdf \
  -html demo/testdata/inside-list.html \
  -template demo/testdata/outside-list-template.html \
  -o output/pdf/inside-list.pdf
```

The first fixture produces four pages with seven markers, including empty, nested and block-first
items. The [second fixture](testdata/inside-prefix.html) isolates a marker-only 17px receiving frame and a wider suffix
frame; its repeated `M` word is a deterministic width control. The marker appears
once, consumes no source bytes and is absent from the resumed text fragment.
Both proofs use retained capture/rewrite/replay; no marker font is requested.
The [fractional-edge regression](list_fractional_test.go) checks three inside
shapes, empty/text items and an auto-width atomic interior with fractional padding
in a 100px frame. It verifies PDF operations after preparation closes. CSS core
owns width reconstruction; pagelayout preserves intrinsic bounds through the
paragraph adapter. The demo supplies only integration evidence.
The narrow proof sets `PDFOptions.LossPolicy` to the existing `pagelayout.LossPolicy{Page: 1}`:
this removes split/underfill preferences from the experiment. Default scoring can
prefer skipping the narrow receiver and completing on later pages; nil preserves
that default. No scoring algorithm is changed.

```go
pdfBytes, summary, err := demo.RenderPDF(ctx, demo.PDFOptions{
    FontFile: "../opentype/testdata/fonts/GentiumPlus-R.ttf",
    HTMLFile: "demo/testdata/inside-prefix.html",
    TemplateFile: "demo/testdata/inside-prefix-template.html",
    LossPolicy: &pagelayout.LossPolicy{Page: 1},
})
// Check err, then write pdfBytes to output/pdf/inside-prefix.pdf.
```

To use the same YAML font mappings as `tycli`:

```sh
go run ./demo/cmd/two-page-pdf -fonts tycli/examples/fonts.yaml
```

`-fonts` selects a complete mapping in place of the default font. An explicit
`-font` and `-fonts` are mutually exclusive. Without either flag, the existing
Gentium Plus default and embedded two-page example are unchanged.

The mapping has a required `default`, optional ordered `fallbacks`, and
ordered `rules` with `family`, `weight`, `slant` and `path` fields:

```yaml
default: fonts/regular.ttf
fallbacks:
  - fonts/hebrew.ttf
rules:
  - family: serif
    weight: 700
    slant: normal
    path: fonts/bold.ttf
  - slant: italic
    path: fonts/italic.ttf
```

Font paths inside the mapping resolve relative to the YAML file. Rules use
first-match order; omitted match fields are wildcards. Unmatched styles use
`default`, and explicit fallbacks supply missing coverage. CSS still determines
font sizes. Both commands call `fontselection.LoadMapping` and `Prepare`;
unknown fields, duplicate keys and multiple YAML documents are rejected.
File, validation or font-loading errors preserve an existing output PDF.

Faces must satisfy the existing OpenType loader; fonts painted into the PDF
must also meet docrender's static TrueType profile. Sharing the mapping format
does not add CFF or variable-font support to the PDF backend.

To supply HTML content and an HTML page-template collection:

```sh
go run ./demo/cmd/two-page-pdf \
  -html demo/testdata/two-page.html \
  -template demo/testdata/two-page-template.html \
  -o /tmp/custom.pdf \
  -font ../opentype/testdata/fonts/GentiumPlus-R.ttf
```

Replace either input path with your own file. Each flag is optional independently:
omitting `-html` keeps the embedded content, and omitting `-template` keeps the
embedded template. Supplied inputs use the page count selected by pagelayout;
the demo writes all complete selected pages. The embedded HTML/template pair
without additional CSS retains its exactly-two-pages check, tuned for Gentium
Plus Regular; choosing different font metrics can change pagination.

Add one CSS file for content and one for the page-template collection:

```sh
go run ./demo/cmd/two-page-pdf \
  -css content.css -template-css pages.css \
  -o output/pdf/styled.pdf
```

Each CSS flag is optional independently and works with either embedded or
file-supplied HTML. `-css` styles only content; `-template-css` styles only the
page-template collection. Each file is an additional author stylesheet after
its input's embedded head styles. Pagelayout applies normal specificity, inline
precedence and `!important`; the demo does not rewrite declarations. For the
embedded template, `.page` selects the sheet and `.main` the main receiver.
CSS overrides can change layout and pagination, so they use the actual selected
page count. Empty CSS files leave the existing styles intact.

Command-line paths, including both CSS paths, `-fonts`, `-font` and `-o`, are
relative to the current working directory, not to the content or template file.
A supplied file is read as local input; read, parse or supported-profile errors
are reported without falling back
to the embedded example. Filenames are retained in loader diagnostics.

The template must use pagelayout's HTML collection format, including
`<template id="..." data-type="page">` definitions and receiving frames with
`flow-from:main` for ordinary body content. The embedded files are starting
points for both formats. Content and template CSS must stay within pagelayout's
supported profiles. Use embedded `<style>` blocks, inline styles or the explicitly
named CSS files. Linked stylesheets, CSS imports and other linked resources are
not fetched. CSS read, syntax and profile errors report the source filename and
preserve existing output; failed CSS does not fall back to the embedded styles.

## Optional print-paint changes

To remove backgrounds and use one text color without changing layout:

```sh
go run ./demo/cmd/two-page-pdf \
  -suppress-backgrounds -text-color '#204060' \
  -o output/pdf/two-page-rewritten.pdf
```

Both flags are optional independently and work with embedded or file-based
inputs. Add them to the notebook command above to apply the same policy to that
example. Omitting both keeps the original PDF output unchanged.

`-suppress-backgrounds` removes page, frame and box background fills, including
atomic-box backgrounds and an unused frame's background accent. Borders remain
in their established order. It does not replace backgrounds with white paint.
`-text-color` accepts exactly `#RRGGBB` (case-insensitive hexadecimal) and paints
every captured glyph run and list marker with that opaque color; quote it in the shell. An
explicit `'#000000'` selects black. Omission preserves captured colors; an empty
or malformed value is an error. This is a CLI RGB notation, not a CSS expression.

The options run through `print.Rewrite` after complete page capture and before
PDF destination creation and replay. They change only print paint: page sizes,
pagination, font choices, glyph positions, paragraph order and atomic interiors
remain determined by the existing pipeline. Recoloring also replaces originally
transparent glyph paint. Suppression/recoloring can remove paint unsupported by
the PDF target before replay, but cannot bypass a loader or capture error.

The library entry point is:

```go
data, summary, err := demo.RenderPDF(ctx, demo.PDFOptions{
    FontsFile:       mappingFile, // or FontFile: fontFile; exactly one is required
    HTMLFile:        htmlFile, // empty selects embedded content
    TemplateFile:    pageFile, // empty selects embedded page template
    CSSFile:         contentCSSFile, // empty adds no content stylesheet
    TemplateCSSFile: templateCSSFile, // empty adds no template stylesheet
    SuppressBackgrounds: true, // optional: remove page/frame/box background fills
    TextColor:      &color.NRGBA{R: 32, G: 64, B: 96, A: 255}, // nil preserves glyph and marker paint
})
```

The `TextColor` value uses Go's `image/color` package and is copied before input
processing; keep the supplied value stable while the call starts. Library callers
can supply any NRGBA color, with PDF alpha support checked during replay.

It reads and closes its input files during the call, returns complete PDF bytes
on success and leaves destination I/O to the caller. The command writes a
temporary file beside the destination and renames it only after completion,
preserving existing output on input, preparation, layout,
capture, rewrite, replay or writing failure. Ctrl+C cancels at the pipeline's supported
cancellation boundaries.

## What the example exercises

By default, the embedded [source](testdata/two-page.html) and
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

1. `pagelayout/content` and `template` load the HTML/CSS, including any explicit
   CSS file through their existing `LoadOptions.Stylesheets` inputs.
2. `fontselection` loads the explicit file/mapping into a closed selection;
   `pagelayout/preparation/typography` uses its style mapper and OpenType services.
3. `pagelayout.Pagination` selects complete output; the preparation session
   closes before selected sequences are delivered with `Shipout`.
4. `print.CapturePage` supplies a temporary target for one selected page.
   `pagelayout/paint/typography.WalkPage` combines box traversal with
   `FragmentResult` glyph ranges and the existing atomic anchors inside capture.
5. `docrender/adapter/pagelayout.Decorations(target)` converts page, frame and box
   decoration to immutable `print.Batch` submissions.
   `docrender/adapter/typography.FragmentGlyphs(target)` converts each selected
   glyph range and its supplied origin into a batch, preserving interleaving.
6. If either paint option is enabled, `print.Rewrite` publishes a new immutable
   page after all operation transformations succeed. It preserves the captured
   source and the established order of retained drawing.
7. The resulting page's `Size()` supplies dimensions for the PDF destination.
   `print.ReplayPage` submits the complete page as one batch to
   `pdf.Page.Submit`, which validates the whole page and stages required fonts
   before changing PDF drawing or resource usage.
8. Each page is captured, optionally rewritten and replayed before the next is visited. `pdf.Document`
   serializes only after every selected page succeeds.

Both adapters share the temporary capture target. The demo's callback wrappers
count selected glyphs, atomics and continued fragments during capture; they
introduce no drawing or paragraph ordering. `summary.Pages` counts successful
replays. On failure the other counts may include material from the failed page,
but no partial PDF bytes are returned, even after earlier pages have replayed.
See [page capture and replay](../../docrender/print/README.md),
the [decoration adapter](../../docrender/adapter/pagelayout/README.md),
[typography adapter](../../docrender/adapter/typography/README.md) and
[PDF batch target](../../docrender/pdf/README.md#submit-neutral-batches) for contracts.

Errors identify the capture, rewrite, PDF-page creation or replay phase and page number.
Capture errors preserve traversal/adapter causes. PDF rejection occurs after
traversal and reports an operation index in the resulting page's paint sequence;
it no longer carries a traversal callback's local index. Error causes remain
available through `errors.Is`/`errors.As`. Capture retains immutable drawing data
and fonts; optional rewriting retains immutable resources and replay preserves
the resulting order.

Frame attachment and atomic interior placement belong to the existing
pagelayout traversal. The demo does not add another transform or traversal.
Paragraph shaping, visual order, cluster/style decisions and glyph paint
mapping remain authoritative in khipu/typography. Painting does not extract
glyph outlines, reopen fonts, reshape or remeasure.

The example uses the existing bounded solid-decoration profile. Semantic text
remains deferred: there are no new source-text mappings, `ToUnicode` or
`ActualText` additions, and text extraction is not a validation target.
There is no display-list design or additional CSS paint-order policy here.

## Preformatted text proofs

The pagelayout route admits `white-space:normal` and `pre`, including the HTML
pre hint and mixed scopes. [The pre fixture](testdata/pre/README.md) compares a
highlighted listing in wide and narrow allocations. Spaces keep fixed shaper
advances, each remaining tab becomes four spaces, and only explicit LF controls
break pre lines. No monospace font is inferred. Other whitespace modes, tab-size
and authored overflow controls remain rejected; dynamic content-height mode
stays normal-only.

```sh
go run demo/testdata/pre/proof.go
```

This explicitly generates the fixture's SVG controls and
`output/pdf/pre-wide.pdf` / `output/pdf/pre-narrow.pdf` using the pinned sibling
Gentium Plus font. Review changes before accepting new controls. The SVG helper
`demo.RenderPreSVG` consumes retained paragraph geometry and outlines after
preparation closes. It shows the allocation and expands its viewport to include
overflow. PDF uses the existing capture/replay path and finite page media; the
fixture's long line exceeds the narrow receiver but stays inside its page.
Neither renderer reshapes or refits text. The older TUI paragraph/document
experiments retain their separate normal-only admission.

## Verification

```sh
go test ./fontselection ./tycli ./demo/...
go test -race ./fontselection ./tycli ./demo/...
go build ./...
go vet ./...
```

The integration test parses the generated PDF strictly, checks both page sizes,
frame attachment, page/receiver decoration, positioned glyph counts and selected
atomic/continuation coverage. File-input tests check that the same example
produces identical bytes, that each input can be overridden independently, and
that custom content selects one or three pages with the supplied sheet size.
A shorter custom receiver spreads the embedded content over four pages.
CSS tests check independent content/template overrides, actual pagination,
author cascade precedence, empty stylesheets and filename-bearing failures.
Font-mapping tests check emitted font programs and glyph IDs for family, weight,
slant, first-match rules and explicit Hebrew fallback. The supplied tycli mapping
reproduces the default PDF byte-for-byte.
Failure tests verify cancellation, explicit-font errors and file/loader errors.
Replay-target rejection tests cover page, frame, box and glyph paint, preserving
error causes and page-wide operation indexes. Capture-failure tests retain
traversal causes, and a second-page replay rejection publishes no earlier pages.
CLI tests verify that capture failures and first/later-page replay rejections
preserve the existing PDF and leave no temporary output behind.
Rewrite tests exercise suppression, recoloring and their combination with both
examples, comparing exact glyph IDs, fonts, positions and order. They also check
unchanged borders, retained atomic/continuation counts, copied color ownership,
invalid CLI colors, unsupported rewritten alpha and complete-output failure handling.

For visual inspection, render both pages with Poppler:

```sh
mkdir -p /tmp/tytui-pdf-preview
pdftoppm -r 110 -png output/pdf/two-page-demo.pdf /tmp/tytui-pdf-preview/page
qpdf --check output/pdf/two-page-demo.pdf
```

Generated PDFs belong under `output/` and are ignored by version control.
