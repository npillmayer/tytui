# GFM table integration proof

BOX-TABLE-06 evidence, 2026-12-10. Run from the tytui module directory:

```sh
go run ./demo/cmd/gfm-table-svg -width 460 -out /tmp/table-wide.svg
go run ./demo/cmd/gfm-table-svg -width 300 -out /tmp/table-narrow.svg
go test ./demo ./documentlayout ./htmlinput -count=1
```

The command uses [table.md](table.md), [table.css](table.css),
[fonts.yaml](fonts.yaml) and [sample.png](sample.png). Goldmark v1.7.13 supplies
the GFM parser and HTML5 cell alignment styles; no Markdown table parsing is
implemented here. The source has no raw HTML. The proof wrapper rejects raw
HTML and opts Markdown images into the existing local image loader. CSS gives
the image its 48×24 CSS-pixel size before core projection. Nothing is fetched at
runtime. Source maps address decoded generated HTML, not Markdown byte offsets.

[Wide proof](table-wide.svg) and [narrow proof](table-narrow.svg) were rasterized
and visually inspected. Both retain 15 cell groups, 105 glyphs and one image.
At 460px the long first body cell wraps to two lines; at 300px it wraps to four.
Columns stay aligned across all rows; cells are top-aligned within shared row
heights. Header backgrounds, separate solid borders, both spacing axes, centered
state text and right-aligned counts remain visible. The short row has two empty
cells and the excess fourth cell is absent. Dashed content/line rectangles and
thin purple box outlines are diagnostic overlays, not authored decoration.

[tables_test.go](../../tables_test.go) checks the real GFM shape, inline syntax,
wrapping, image dimensions, owner/source associations, exact bold/italic font
hashes and unchanged older output after resize. Goldmark's padded empty cells
carry no alignment styles; they contain no text to align.
[documentlayout/table_test.go](../../../documentlayout/table_test.go) covers
physical cell alignment with both breakers, empty cells, separate decoration,
unsupported styles/spans/ancestry and malformed core input. An injected later-cell
preparation failure publishes no result and leaves the prior SVG/geometry intact.
Core finite-fit/scope evidence remains in css-box-layout's BOX-TABLE-05 tests and
public example.

This proof certifies the bounded continuous-flow document adapter. It does not
enable tables in `pagelayout/content`, constrained pagination, the PDF demo or the
older direct-paragraph `LayoutFlow` experiment. Row splitting, repeated headers,
spans, border collapse, arbitrary cell blocks, RTL table geometry and richer CSS
paint remain unsupported. The adapter requires CSS alignment instead of legacy
HTML alignment attributes and absolute spacing instead of unresolved em spacing.
Inline code uses the explicitly chosen Gentium family and color; no implicit
monospace substitution is performed.

## Release checks

Passed on 2026-12-10 with the local sibling wiring:

- css-box-layout and w3c-dom: `go test ./... -count=1`,
  `go test -race ./... -count=1`, `go build ./...` and `go vet ./...`.
- tytui: `go test ./documentlayout ./htmlinput ./demo/... -count=1`,
  the same suite with `-race`, `go build ./...` and `go vet ./...`.
- The independent core table checker: 70 cases and 23 numeric/geometry oracles.

## Font provenance

The regular face is the existing explicit sibling fixture
`../../../../opentype/testdata/fonts/GentiumPlus-R.ttf`. The bold and italic files
are unmodified static Gentium Plus fonts from the
[Google Fonts distribution](https://github.com/google/fonts/tree/main/ofl/gentiumplus),
downloaded 2026-12-10 and retained under [SIL OFL 1.1](fonts/OFL.txt). Tests never
download or discover fonts. The current loader rejects the bundled Go font
fixtures because they have no GSUB table; no fallback or parser relaxation is used.

| File | SHA-256 |
| --- | --- |
| `GentiumPlus-Bold.ttf` | `716c4a16887550b13f40b408df5dad6c410c72a00867c5fe802a9ed483e3fb8d` |
| `GentiumPlus-Italic.ttf` | `18df1f3ddf09cf72338f25c45ca0d1922fb5e86cdd748522dbd6bede4fb1f99d` |

The image is an original deterministic four-color PNG test fixture. It carries
no external resource dependency or font.
