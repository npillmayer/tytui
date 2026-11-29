package demo_test

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/carlos7ags/folio/reader"

	"tytui/demo"
)

const fixtureFont = "../../opentype/testdata/fonts/GentiumPlus-R.ttf"

func TestEmbeddedTwoPagePDF(t *testing.T) {
	data, summary, err := demo.RenderPDF(context.Background(), demo.PDFOptions{FontFile: fixtureFont})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Pages != 2 || summary.AtomicBoxes != 2 || summary.ContinuedFragments < 2 {
		t.Fatalf("fixture coverage: %+v", summary)
	}
	document, err := reader.ParseWithOptions(data, reader.ReadOptions{Strictness: reader.StrictnessStrict})
	if err != nil {
		t.Fatal(err)
	}
	if document.PageCount() != 2 {
		t.Fatalf("serialized page count: %d", document.PageCount())
	}
	glyphs := 0
	for i := range 2 {
		page, err := document.Page(i)
		if err != nil {
			t.Fatal(err)
		}
		if page.Width != 480 || page.Height != 660 {
			t.Fatalf("page %d size: %g x %g", i+1, page.Width, page.Height)
		}
		stream, err := page.ContentStream()
		if err != nil {
			t.Fatal(err)
		}
		pageGlyphs, matrices := 0, 0
		var rectangles [][4]float64
		for _, op := range reader.ParseContentStream(stream) {
			switch op.Operator {
			case "re":
				var rect [4]float64
				for j := range rect {
					rect[j] = number(t, op.Operands[j])
				}
				rectangles = append(rectangles, rect)
			case "Tm":
				x, y := number(t, op.Operands[4]), number(t, op.Operands[5])
				if x < 0 || x > page.Width || y < 0 || y > page.Height {
					t.Fatalf("page %d glyph outside sheet: %g, %g", i+1, x, y)
				}
				// The template's frame attachment and both levels of box edges
				// precede the first source paragraph on each page.
				if matrices == 0 && math.Abs(x-63) > 1e-6 {
					t.Fatalf("page %d first glyph X: %g, want 63 bp", i+1, x)
				}
				matrices++
			case "Tj":
				pageGlyphs++
			}
		}
		if pageGlyphs == 0 || matrices != pageGlyphs {
			t.Fatalf("page %d: %d glyphs, %d positioned origins", i+1, pageGlyphs, matrices)
		}
		glyphs += pageGlyphs
		// Page ground, main receiver background, and an empty accent receiver.
		// These are PDF bottom-left coordinates after one CSS-px conversion.
		for _, want := range [][4]float64{
			{0, 0, 480, 660},
			{36, 52.5, 409.5, 574.5},
			{36, 36.75, 408, 2.25},
		} {
			found := false
			for _, got := range rectangles {
				if got == want {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("page %d missing decoration rectangle %v", i+1, want)
			}
		}
	}
	if glyphs != summary.Glyphs {
		t.Fatalf("serialized %d glyphs; traversal reported %d", glyphs, summary.Glyphs)
	}
	if bytes.Contains(data, []byte("/ToUnicode")) || bytes.Contains(data, []byte("/ActualText")) {
		t.Fatal("demo unexpectedly introduced semantic text")
	}
	fromFiles, fileSummary, err := demo.RenderPDF(context.Background(), demo.PDFOptions{
		FontFile: fixtureFont, HTMLFile: "testdata/two-page.html", TemplateFile: "testdata/two-page-template.html",
	})
	if err != nil || fileSummary != summary || !bytes.Equal(fromFiles, data) {
		t.Fatalf("file inputs changed the embedded example: %+v, %v", fileSummary, err)
	}
	mapped, mappedSummary, err := demo.RenderPDF(context.Background(), demo.PDFOptions{
		FontsFile: "../tycli/examples/fonts.yaml",
	})
	if err != nil || mappedSummary != summary || !bytes.Equal(mapped, data) {
		t.Fatalf("tycli's mapping changed the embedded example: %+v, %v", mappedSummary, err)
	}
	emptyCSS := filepath.Join(t.TempDir(), "empty.css")
	writeInput(t, emptyCSS, "")
	unstyled, unstyledSummary, err := demo.RenderPDF(context.Background(), demo.PDFOptions{
		FontFile: fixtureFont, CSSFile: emptyCSS, TemplateCSSFile: emptyCSS,
	})
	if err != nil || unstyledSummary != summary || !bytes.Equal(unstyled, data) {
		t.Fatalf("empty CSS changed the embedded defaults: %+v, %v", unstyledSummary, err)
	}
}

func TestPDFFailuresPublishNoBytes(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if data, _, err := demo.RenderPDF(ctx, demo.PDFOptions{FontFile: fixtureFont}); !errors.Is(err, context.Canceled) || data != nil {
		t.Fatalf("canceled: %d bytes, %v", len(data), err)
	}
	missing := filepath.Join(t.TempDir(), "missing.ttf")
	if data, _, err := demo.RenderPDF(context.Background(), demo.PDFOptions{FontFile: missing}); !errors.Is(err, fs.ErrNotExist) || data != nil {
		t.Fatalf("missing font: %d bytes, %v", len(data), err)
	}
	if data, _, err := demo.RenderPDF(context.Background(), demo.PDFOptions{}); err == nil || data != nil {
		t.Fatalf("implicit font: %d bytes, %v", len(data), err)
	}
	if data, _, err := demo.RenderPDF(context.Background(), demo.PDFOptions{
		FontFile: fixtureFont, FontsFile: "../tycli/examples/fonts.yaml",
	}); err == nil || data != nil {
		t.Fatalf("ambiguous fonts: %d bytes, %v", len(data), err)
	}
	if data, _, err := demo.RenderPDF(ctx, demo.PDFOptions{
		FontsFile: "../tycli/examples/fonts.yaml",
	}); !errors.Is(err, context.Canceled) || data != nil {
		t.Fatalf("canceled mapping: %d bytes, %v", len(data), err)
	}
	for _, opts := range []demo.PDFOptions{
		{FontFile: fixtureFont, HTMLFile: missing},
		{FontFile: fixtureFont, TemplateFile: missing},
		{FontFile: fixtureFont, CSSFile: missing},
		{FontFile: fixtureFont, TemplateCSSFile: missing},
		{FontsFile: missing},
	} {
		if data, _, err := demo.RenderPDF(context.Background(), opts); !errors.Is(err, fs.ErrNotExist) ||
			data != nil || !strings.Contains(err.Error(), missing) {
			t.Fatalf("missing input: %d bytes, %v", len(data), err)
		}
	}
	invalid := filepath.Join(t.TempDir(), "invalid-template.html")
	writeInput(t, invalid, "<html><body>No page-template definitions.</body></html>")
	if data, _, err := demo.RenderPDF(context.Background(), demo.PDFOptions{
		FontFile: fixtureFont, TemplateFile: invalid,
	}); err == nil || data != nil || !strings.Contains(err.Error(), invalid) {
		t.Fatalf("invalid template: %d bytes, %v", len(data), err)
	}
}

func TestPDFFileInputsSelectActualPages(t *testing.T) {
	dir := t.TempDir()
	onePage, threePages, pageTemplate := filepath.Join(dir, "one.html"), filepath.Join(dir, "three.html"), filepath.Join(dir, "pages.html")
	writeInput(t, onePage, "<html><body style='hyphens:none'><p>A short custom document.</p></body></html>")
	writeInput(t, threePages, "<html><body style='hyphens:none'><p>First sheet.</p>"+
		"<p style='break-before:page'>Second sheet.</p><p style='break-before:page'>Third sheet.</p></body></html>")
	original, err := os.ReadFile("testdata/two-page-template.html")
	if err != nil {
		t.Fatal(err)
	}
	// Change the sheet and shorten the receiver. Overriding only the template
	// must also lift the two-page check and paginate all embedded content.
	writeInput(t, pageTemplate, strings.NewReplacer("640px", "720px", "880px", "960px", "732px", "450px").Replace(string(original)))
	for _, tc := range []struct {
		name, html, template string
		pages                int
		width, height        float64
	}{
		{"HTML only", onePage, "", 1, 480, 660},
		{"template only", "", pageTemplate, 4, 540, 720},
		{"both", threePages, pageTemplate, 3, 540, 720},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, summary, err := demo.RenderPDF(context.Background(), demo.PDFOptions{
				FontFile: fixtureFont, HTMLFile: tc.html, TemplateFile: tc.template,
			})
			if err != nil {
				t.Fatal(err)
			}
			document, err := reader.ParseWithOptions(data, reader.ReadOptions{Strictness: reader.StrictnessStrict})
			if err != nil {
				t.Fatal(err)
			}
			if summary.Pages != tc.pages || document.PageCount() != tc.pages || summary.Glyphs == 0 {
				t.Fatalf("selected output: %+v, PDF pages %d", summary, document.PageCount())
			}
			for i := range tc.pages {
				page, err := document.Page(i)
				if err != nil {
					t.Fatal(err)
				}
				if page.Width != tc.width || page.Height != tc.height {
					t.Fatalf("sheet size: %g x %g", page.Width, page.Height)
				}
			}
		})
	}
}

func writeInput(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func number(t *testing.T, token reader.Token) float64 {
	t.Helper()
	value, err := strconv.ParseFloat(token.Value, 64)
	if err != nil {
		t.Fatal(err)
	}
	return value
}
