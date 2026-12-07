package demo_test

import (
	"path/filepath"
	"testing"

	"github.com/carlos7ags/folio/reader"
	"tytui/demo"
)

func TestFractionalListEdgesPDF(t *testing.T) {
	dir := t.TempDir()
	input, template := filepath.Join(dir, "list.html"), filepath.Join(dir, "template.html")
	writeInput(t, input, `<body style="hyphens:none;margin:0;font-size:20.3px;color:#204060"><ul style="padding:0;margin:0;list-style:disc inside"><li style="padding:0.1px"></li><li style="padding:0.1px;list-style-type:circle">a</li><li style="padding:0.1px;list-style-type:square"><span style="display:inline-block"><div style="padding:0.1px">a</div></span></li></ul></body>`)
	writeInput(t, template, `<style>.page{width:240px;height:240px}.main{position:fixed;left:20px;top:20px;width:100px;height:200px;flow-from:main}</style><body><template id="fractional" data-type="page"><div class="page"><div class="main"></div></div></template></body>`)
	data, summary, err := demo.RenderPDF(t.Context(), demo.PDFOptions{FontFile: fixtureFont, HTMLFile: input, TemplateFile: template})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Pages != 1 || summary.Markers != 3 || summary.Glyphs != 2 || summary.AtomicBoxes != 1 {
		t.Fatal("lost fractional list material", summary)
	}
	// RenderPDF closes preparation before retained capture/replay. Verify the
	// resulting stream as well as the selected marker and glyph counts.
	doc, err := reader.ParseWithOptions(data, reader.ReadOptions{Strictness: reader.StrictnessStrict})
	if err != nil {
		t.Fatal(err)
	}
	page, err := doc.Page(0)
	if err != nil {
		t.Fatal(err)
	}
	stream, err := page.ContentStream()
	if err != nil {
		t.Fatal(err)
	}
	curves, strokes := 0, 0
	for _, op := range reader.ParseContentStream(stream) {
		if op.Operator == "c" {
			curves++
		}
		if op.Operator == "S" {
			strokes++
		}
	}
	if curves != 8 || strokes != 1 {
		t.Fatal("missing/repeated disc or circle", curves, strokes)
	}
}
