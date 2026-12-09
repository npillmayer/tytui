# Retained preformatted text proofs

PRE-5's public pagelayout experiment uses the same [highlighted source](content.html)
at 650px and 180px allocations. The HTML parser removes the first LF immediately
after `<pre>`; the second remains a leading blank line. The processed paragraph
has six lines, including an interior blank line. Its terminal LF ends the last
line without adding another. Tabs expand to four ordinary fixed-advance spaces;
trailing spaces survive. No optional break or space justification is introduced.

The explicit font is `opentype/testdata/fonts/GentiumPlus-R.ttf` in the sibling
checkout, SHA-256
`fa09788adcc651d77eba7d96f8cc3a600d6484c58e3b4ff79c2b2464dbfea6f8`.
It is intentionally proportional: pre does not silently select a monospace font.
Syntax colors bypass typesetter styles and reach retained glyph paint.

Run from the tytui root:

```sh
go run demo/testdata/pre/proof.go
go test ./demo -run TestPreRetainedSVGAndPDF -count=1
```

The generator writes only these two new SVG controls and the corresponding PDFs
under `output/pdf/`. `wide.svg` and `narrow.svg` show paragraph allocation and
baseline guides, with an expanded viewport. The PDF templates provide a blue
receiver at (24px, 24px) on an explicitly finite 800×340px page (600×255bp).
The narrow listing visibly exceeds the receiver; all glyphs remain inside the
page. No clipping is requested or emitted. Authored CSS overflow controls are
rejected rather than silently interpreted as this profile's behavior.

Both proof routes close preparation before rendering. Tests compare all glyph
IDs, source anchors, positions and colors between widths, check blank-line struts,
separate allocation/text bounds, and compare the SVG outlines' positions with
decoded PDF glyph operations. PDF syntax/media and SVG XML are validated. The
PDF pages were rendered with Poppler and visually inspected on 2026-12-09.
Keep these controls tied to the numeric assertions; inspect behavioral changes
before regenerating them. Existing normal/replay controls are unaffected.

The pre document policy is physical-left alignment for both LTR and RTL. The
separate `TestPreRTLRetainedAlignment` regression uses the pinned sibling Noto
Sans Hebrew fixture to compare LF/EOF termination, two-line origins and narrow
visible overflow through both retained SVG and PDF. No RTL glyph-order change
or post-layout renderer correction is used. Generated inside-marker regression
coverage lives in khipu, typography and pagelayout, where the policies are owned.

Line-guide widths include the physical right skip used for ragged-right
alignment. Short and blank lines therefore span their allocation; overlong lines
retain their full source advance. The mixed-mode alignment follow-up changed
only these guides in the SVG controls. Glyph paths, positions, paint and viewport
bounds stayed identical; the tests retain the original natural source widths.

`PreProof.Allocation` and `PreProof.TextBounds` use the receiving rectangle's
origin in CSS pixels. Outline records and SVG use that same origin in big points
(0.75bp per CSS pixel). Text bounds describe source advances, including preserved
spaces, without right-skip slack or generated/atomic material; they are not ink
bounds. The diagnostic rectangles use float64 so adding a fractional used origin
to local text bounds does not narrow the translation back to float32.
`TestPreProofReceiverCoordinates` covers padding, nested signed margins, overflow,
blank lines and a fractional origin plus a nonzero local text offset. Existing
SVG controls are unchanged by this metadata correction.
