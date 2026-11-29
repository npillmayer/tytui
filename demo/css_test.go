package demo_test

import (
	"context"
	"math"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlos7ags/folio/reader"

	"tytui/demo"
)

func TestPDFCSSOverridesEmbeddedInputsIndependently(t *testing.T) {
	dir := t.TempDir()
	css, templateCSS := filepath.Join(dir, "content.css"), filepath.Join(dir, "pages.css")
	writeInput(t, css, "p { color:#ff0000!important }")
	writeInput(t, templateCSS, ".page {width:720px;height:960px} .main {height:450px}")
	for _, tc := range []struct {
		name, css, templateCSS string
		pages                  int
		width, height          float64
		firstColor             [3]float64
	}{
		{"content only", css, "", 2, 480, 660, [3]float64{1, 0, 0}},
		{"template only", "", templateCSS, 4, 540, 720, [3]float64{82.0 / 255, 124.0 / 255, 114.0 / 255}},
		{"both", css, templateCSS, 4, 540, 720, [3]float64{1, 0, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, summary, err := demo.RenderPDF(context.Background(), demo.PDFOptions{
				FontFile: fixtureFont, CSSFile: tc.css, TemplateCSSFile: tc.templateCSS,
			})
			if err != nil {
				t.Fatal(err)
			}
			document, err := reader.ParseWithOptions(data, reader.ReadOptions{Strictness: reader.StrictnessStrict})
			if err != nil {
				t.Fatal(err)
			}
			if summary.Pages != tc.pages || document.PageCount() != tc.pages {
				t.Fatalf("page count: %+v, PDF %d", summary, document.PageCount())
			}
			for i := range tc.pages {
				page, err := document.Page(i)
				if err != nil {
					t.Fatal(err)
				}
				if page.Width != tc.width || page.Height != tc.height {
					t.Fatalf("sheet %d: %g x %g", i+1, page.Width, page.Height)
				}
			}
			page, _ := document.Page(0)
			stream, err := page.ContentStream()
			if err != nil {
				t.Fatal(err)
			}
			colors := glyphColors(t, stream)
			if len(colors) == 0 {
				t.Fatal("no glyphs")
			}
			assertColor(t, colors[0], tc.firstColor)
		})
	}
}

func TestPDFAdditionalCSSUsesAuthorCascade(t *testing.T) {
	dir := t.TempDir()
	html, pageTemplate := filepath.Join(dir, "input.html"), filepath.Join(dir, "pages.html")
	css, templateCSS := filepath.Join(dir, "content.css"), filepath.Join(dir, "pages.css")
	writeInput(t, html, `<html><head><style>
		body {hyphens:none} p {color:#0000ff} #specific {color:#0000ff}
		</style></head><body><p>A</p><p id="specific">B</p>
		<p style="color:#008000">C</p><p class="force" style="color:#008000">D</p>
		</body></html>`)
	writeInput(t, pageTemplate, `<html><head><style>
		.sheet {width:360px;height:280px}
		.receiver {position:fixed;left:20px;top:20px;width:300px;height:220px;flow-from:main}
		</style></head><body><template id="custom" data-type="page">
		<div class="sheet"><div class="receiver"></div></div></template></body></html>`)
	writeInput(t, css, "p {color:#ff0000} p.force {color:#ff0000!important}")
	writeInput(t, templateCSS, ".sheet {width:400px;height:300px}")
	data, _, err := demo.RenderPDF(context.Background(), demo.PDFOptions{
		FontFile: fixtureFont, HTMLFile: html, TemplateFile: pageTemplate,
		CSSFile: css, TemplateCSSFile: templateCSS,
	})
	if err != nil {
		t.Fatal(err)
	}
	document, err := reader.ParseWithOptions(data, reader.ReadOptions{Strictness: reader.StrictnessStrict})
	if err != nil {
		t.Fatal(err)
	}
	if document.PageCount() != 1 {
		t.Fatalf("pages: %d", document.PageCount())
	}
	page, err := document.Page(0)
	if err != nil {
		t.Fatal(err)
	}
	if page.Width != 300 || page.Height != 225 {
		t.Fatalf("template CSS did not override embedded geometry: %g x %g", page.Width, page.Height)
	}
	stream, err := page.ContentStream()
	if err != nil {
		t.Fatal(err)
	}
	colors := glyphColors(t, stream)
	// Equal specificity: later sheet wins. Greater specificity and inline
	// declarations survive. Author !important beats a normal inline declaration.
	want := [][3]float64{{1, 0, 0}, {0, 0, 1}, {0, 128.0 / 255, 0}, {1, 0, 0}}
	if len(colors) != len(want) {
		t.Fatalf("glyph colors: %v", colors)
	}
	for i := range want {
		assertColor(t, colors[i], want[i])
	}
}

func TestPDFCSSFailuresPublishNoBytes(t *testing.T) {
	for _, css := range []string{"p {color:red;broken}", "p {transform:none}"} {
		path := filepath.Join(t.TempDir(), "bad.css")
		writeInput(t, path, css)
		for _, opts := range []demo.PDFOptions{
			{FontFile: fixtureFont, CSSFile: path},
			{FontFile: fixtureFont, TemplateCSSFile: path},
		} {
			data, _, err := demo.RenderPDF(context.Background(), opts)
			if err == nil || data != nil || !strings.Contains(err.Error(), path) {
				t.Fatalf("CSS failure: %d bytes, %v", len(data), err)
			}
		}
	}
}

func glyphColors(t *testing.T, stream []byte) [][3]float64 {
	t.Helper()
	var current [3]float64
	var colors [][3]float64
	for _, op := range reader.ParseContentStream(stream) {
		switch op.Operator {
		case "rg":
			for i := range current {
				current[i] = number(t, op.Operands[i])
			}
		case "Tj":
			colors = append(colors, current)
		}
	}
	return colors
}

func assertColor(t *testing.T, got, want [3]float64) {
	t.Helper()
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-6 {
			t.Fatalf("color: %v, want %v", got, want)
		}
	}
}
