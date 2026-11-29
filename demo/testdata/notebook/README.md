# Notebook: separate PDF inputs

This two-page example supplies all five inputs explicitly. It uses the same
pagelayout and typography traversal as the embedded example. Neutral decoration
and glyph adapters feed `print.CapturePage`; each complete page is sent through
`print.ReplayPage` as one batch to the PDF page's `print.Target` implementation.

From the **tytui module directory**, with the required sibling checkouts:

```sh
go run ./demo/cmd/two-page-pdf \
  -html demo/testdata/notebook/content.html \
  -template demo/testdata/notebook/pages.html \
  -css demo/testdata/notebook/content.css \
  -template-css demo/testdata/notebook/pages.css \
  -fonts demo/testdata/notebook/fonts.yaml \
  -o output/pdf/notebook.pdf
```

| File | Responsibility |
| --- | --- |
| [content.html](content.html) | Paragraphs, continued container, inline-block with its own paragraphs, empty inline box and a Hebrew greeting |
| [content.css](content.css) | Content typography, foregrounds, box decoration and the authored page break |
| [pages.html](pages.html) | Page-template and receiver structure |
| [pages.css](pages.css) | Sheet dimensions, receiver positions, backgrounds and borders |
| [fonts.yaml](fonts.yaml) | Explicit Gentium Plus default/rule and Noto Sans Hebrew coverage fallback |

The HTML files contain no embedded or inline CSS. Both stylesheets are passed
through the command; linked stylesheets and CSS imports are not fetched.
Command-line paths resolve from the working directory. Font paths inside the
YAML resolve from this directory and point into the sibling OpenType checkout.
There is no system font search or download.

With these files and fonts, the result is two 480 × 660 bp pages. One container
continues across the sheets; its border edges reflect the selected fragments.
The inline-block paints its own paragraphs, and an empty inline box still has
decoration. The greeting on page two exercises explicit font fallback and the
existing mixed-direction paragraph pipeline.

Optional print-paint changes use the same files and layout:

```sh
go run ./demo/cmd/two-page-pdf \
  -html demo/testdata/notebook/content.html \
  -template demo/testdata/notebook/pages.html \
  -css demo/testdata/notebook/content.css \
  -template-css demo/testdata/notebook/pages.css \
  -fonts demo/testdata/notebook/fonts.yaml \
  -suppress-backgrounds -text-color '#204060' \
  -o output/pdf/notebook-rewritten.pdf
```

Background suppression removes page, receiver and box fills, including the accent
receiver's background, while keeping borders. Text recoloring applies the chosen
opaque RGB color to every glyph run, including the Hebrew fallback. Either flag
can be used on its own. `print.Rewrite` runs between capture and replay; fonts,
glyph positions, paragraph painting order and pagination stay unchanged.
Without these flags the original notebook output is preserved.

Copy or edit these files to experiment. CSS must stay within pagelayout's
supported profiles; changing content, geometry or fonts can change pagination.
The embedded default remains available by running the command without input
flags. This example preserves the established paragraph painting rules.
Semantic text and display-list design remain deferred.

For a visual check:

```sh
mkdir -p /tmp/tytui-notebook-preview
pdftoppm -r 110 -png output/pdf/notebook.pdf /tmp/tytui-notebook-preview/page
qpdf --check output/pdf/notebook.pdf
```

Generated output belongs under the ignored `output/` directory, not in
`testdata`. The CLI integration test runs these exact input files and checks
the two pages, glyph output and both embedded font programs.
