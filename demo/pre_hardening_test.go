package demo_test

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"tytui/demo"
)

func TestPreRTLRetainedAlignment(t *testing.T) {
	const font = "../../opentype/testdata/fonts/NotoSansHebrew-Regular.ttf"
	for _, tc := range []struct {
		name, source string
		lines        int
	}{
		{"eof", "אבג", 1}, {"lf", "אבג\n", 1},
		{"two-eof", "אבג\nאבג", 2}, {"two-lf", "אבג\nאבג\n", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.source
			var expectedX [3]float64
			dir := t.TempDir()
			input := filepath.Join(dir, "pre.html")
			if err := os.WriteFile(input, []byte("<body style='hyphens:none;font-size:20px'><pre dir='rtl' style='color:red'>"+source+"</pre></body>"), 0600); err != nil {
				t.Fatal(err)
			}
			var wide *demo.PreProof
			for _, width := range []float32{180, 20} {
				proof, err := demo.RenderPreSVG(t.Context(), font, input, width)
				if err != nil {
					t.Fatal(err)
				}
				if proof.Text != source || len(proof.Outline.Glyphs) != 3*tc.lines || len(proof.Outline.Lines) != tc.lines {
					t.Fatal("source/glyph consumption", proof.Text, len(proof.Outline.Glyphs))
				}
				for j, g := range proof.Outline.Glyphs {
					if width == 180 && j < 3 {
						expectedX[j] = g.X
					}
					if g.SourceByte != uint64(7*(j/3)+4-2*(j%3)) || g.Color != "#ff0000ff" || g.X != expectedX[j%3] || j%3 == 0 && g.X != 0 {
						t.Fatal("LF/EOF or width changed left alignment, bidi order or paint", g)
					}
				}
				if wide != nil && !reflect.DeepEqual(wide.Outline.Glyphs, proof.Outline.Glyphs) {
					t.Fatal("overflow changed retained glyphs")
				}
				wide = proof
				template := filepath.Join(dir, "page.html")
				pageHTML := fmt.Sprintf(`<body><template id="pre" data-type="page"><div style="width:800px;height:340px"><div style="position:fixed;left:24px;top:24px;width:%gpx;height:290px;flow-from:main"></div></div></template></body>`, width)
				if err := os.WriteFile(template, []byte(pageHTML), 0600); err != nil {
					t.Fatal(err)
				}
				pdf, summary, err := demo.RenderPDF(t.Context(), demo.PDFOptions{FontFile: font, HTMLFile: input, TemplateFile: template})
				if err != nil {
					t.Fatal(err)
				}
				pages := rewriteEvidence(t, pdf)
				if len(pages) != 1 || summary.Pages != 1 || len(pages[0].Glyphs) != len(proof.Outline.Glyphs) {
					t.Fatal("PDF retained glyph coverage", summary)
				}
				for j, g := range pages[0].Glyphs {
					want := proof.Outline.Glyphs[j]
					if math.Abs(g.Matrix[4]-(18+want.X)) > .00001 || math.Abs(g.Matrix[5]-(255-18-want.Y)) > .00001 {
						t.Fatal("PDF lost retained alignment", g, want)
					}
					if len(g.Code) != 2 || uint16(g.Code[0])<<8|uint16(g.Code[1]) != uint16(want.GlyphID) {
						t.Fatal("PDF changed glyph order", j)
					}
					assertColor(t, g.Ink, [3]float64{1, 0, 0})
				}
			}
		})
	}
}
