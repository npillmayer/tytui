package demo_test

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"math"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/carlos7ags/folio/reader"

	"tytui/demo"
)

const fixtureFont = "../../opentype/testdata/fonts/GentiumPlus-R.ttf"

func TestTwoPagePDF(t *testing.T) {
	data, summary, err := demo.TwoPagePDF(context.Background(), fixtureFont)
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
}

func TestTwoPagePDFFailuresPublishNoBytes(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if data, _, err := demo.TwoPagePDF(ctx, fixtureFont); !errors.Is(err, context.Canceled) || data != nil {
		t.Fatalf("canceled: %d bytes, %v", len(data), err)
	}
	missing := filepath.Join(t.TempDir(), "missing.ttf")
	if data, _, err := demo.TwoPagePDF(context.Background(), missing); !errors.Is(err, fs.ErrNotExist) || data != nil {
		t.Fatalf("missing font: %d bytes, %v", len(data), err)
	}
	if data, _, err := demo.TwoPagePDF(context.Background(), ""); err == nil || data != nil {
		t.Fatalf("implicit font: %d bytes, %v", len(data), err)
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
