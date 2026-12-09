package demo_test

import (
	"bytes"
	"encoding/xml"
	"io"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/carlos7ags/folio/reader"
	"tytui/demo"
)

func TestPreRetainedSVGAndPDF(t *testing.T) {
	const source = "\nfunc main() {\n    println(\"a long line keeps its spaces and never wraps\")  \n\n    // indentation and trailing spaces stay fixed  \n}\n"
	// Pinned source advances from the original fixed-space proof, excluding
	// physical side skips. A short/blank line now fills its allocation with right
	// slack without moving glyphs or changing these natural widths.
	contentWidths := []float64{0, 79.87060546875, 354.2724609375, 0, 290.6689453125, 5.0390625}
	var baseline *demo.PreProof
	var pdfBaseline rewrittenPageEvidence
	for _, tc := range []struct {
		name  string
		width float32
	}{{"wide", 650}, {"narrow", 180}} {
		t.Run(tc.name, func(t *testing.T) {
			proof, err := demo.RenderPreSVG(t.Context(), fixtureFont, "testdata/pre/content.html", tc.width)
			if err != nil {
				t.Fatal(err)
			}
			if proof.Text != source || len(proof.Outline.Lines) != 6 {
				t.Fatalf("source processing or blank/terminal LF semantics changed: %q, %d lines", proof.Text, len(proof.Outline.Lines))
			}
			if proof.Allocation.W != float64(tc.width) || proof.TextBounds.W <= 180 || proof.TextBounds.W >= 650 {
				t.Fatal("allocation and natural text bounds were conflated", proof.Allocation, proof.TextBounds)
			}
			lines := proof.Outline.Lines
			if lines[0].Height <= 0 || lines[3].Height <= 0 {
				t.Fatal("leading/interior blank lines lost their struts", lines)
			}
			for i, line := range lines {
				if line.Width != max(contentWidths[i], .75*float64(tc.width)) {
					t.Fatal("line width did not separate fixed source advance and right slack", i, line)
				}
			}
			colors := map[string]bool{}
			for _, g := range proof.Outline.Glyphs {
				if g.Line == 0 || g.Line == 3 {
					t.Fatal("blank line acquired glyphs", g)
				}
				colors[g.Color] = true
			}
			for _, color := range []string{"#243746ff", "#7c3aedff", "#075985ff", "#b45309ff", "#166534ff"} {
				if !colors[color] {
					t.Fatal("retained highlighting lost", color)
				}
			}
			if baseline != nil {
				if !reflect.DeepEqual(proof.Outline.Glyphs, baseline.Outline.Glyphs) || proof.TextBounds != baseline.TextBounds {
					t.Fatal("width change moved, reshaped or recolored pre glyphs")
				}
				for i, line := range lines {
					if line.TargetWidth != .75*float64(tc.width) {
						t.Fatal("line lost requested allocation", line)
					}
					line.TargetWidth = baseline.Outline.Lines[i].TargetWidth
					line.Width = baseline.Outline.Lines[i].Width // realized right slack varies with the receiver
					if line != baseline.Outline.Lines[i] {
						t.Fatal("width change affected explicit line partition or fixed advances", i)
					}
				}
			}
			want, err := os.ReadFile("testdata/pre/" + tc.name + ".svg")
			if err != nil || !bytes.Equal(proof.SVG, want) {
				t.Fatal("retained SVG differs from reviewed control", err)
			}
			decoder := xml.NewDecoder(bytes.NewReader(proof.SVG))
			for {
				token, err := decoder.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				if element, ok := token.(xml.StartElement); ok && element.Name.Local == "clipPath" {
					t.Fatal("pre proof must show visible overflow")
				}
			}
			pdf, summary, err := demo.RenderPDF(t.Context(), demo.PDFOptions{FontFile: fixtureFont,
				HTMLFile: "testdata/pre/content.html", TemplateFile: "testdata/pre/" + tc.name + "-template.html"})
			if err != nil {
				t.Fatal(err)
			}
			pages := rewriteEvidence(t, pdf)
			if len(pages) != 1 || summary.Pages != 1 || pages[0].Size != [2]float64{600, 255} {
				t.Fatal("finite PDF media changed", summary, pages)
			}
			page := pages[0]
			if len(page.Glyphs) != len(proof.Outline.Glyphs) || summary.Glyphs != len(page.Glyphs) {
				t.Fatalf("SVG/PDF retained glyph count differs: %d / %d", len(proof.Outline.Glyphs), len(page.Glyphs))
			}
			beyondNarrow := false
			for i, glyph := range page.Glyphs {
				g := proof.Outline.Glyphs[i]
				x, y := glyph.Matrix[4], glyph.Matrix[5]
				if math.Abs(x-(18+g.X)) > .00001 || math.Abs(y-(255-18-g.Y)) > .00001 {
					t.Fatalf("PDF moved retained glyph %d: (%g,%g), SVG (%g,%g)", i, x, y, g.X, g.Y)
				}
				if len(glyph.Code) != 2 || uint16(glyph.Code[0])<<8|uint16(glyph.Code[1]) != uint16(g.GlyphID) {
					t.Fatal("PDF changed retained glyph identity", i)
				}
				var rgb [3]float64
				for channel := range rgb {
					v, err := strconv.ParseUint(g.Color[1+2*channel:3+2*channel], 16, 8)
					if err != nil {
						t.Fatal(err)
					}
					rgb[channel] = float64(v) / 255
				}
				assertColor(t, glyph.Ink, rgb)
				if x < 0 || x >= 600 || y < 0 || y >= 255 {
					t.Fatal("proof overflow exceeds finite PDF page media", glyph)
				}
				beyondNarrow = beyondNarrow || x > 18+.75*180
			}
			if !beyondNarrow {
				t.Fatal("proof no longer exercises visible horizontal overflow")
			}
			if baseline != nil && !reflect.DeepEqual(page.Glyphs, pdfBaseline.Glyphs) {
				t.Fatal("PDF allocation change altered glyph identities, positions or colors")
			}
			doc, err := reader.Parse(pdf)
			if err != nil {
				t.Fatal(err)
			}
			p, err := doc.Page(0)
			if err != nil {
				t.Fatal(err)
			}
			stream, err := p.ContentStream()
			if err != nil {
				t.Fatal(err)
			}
			for _, op := range reader.ParseContentStream(stream) {
				if strings.TrimSuffix(op.Operator, "*") == "W" {
					t.Fatal("PDF introduced clipping")
				}
			}
			baseline, pdfBaseline = proof, page
		})
	}
}
