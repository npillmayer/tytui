package demo_test

import (
	"bytes"
	"context"
	"errors"
	"image/color"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/carlos7ags/folio/reader"
	"github.com/npillmayer/docrender/pdf"
	"github.com/npillmayer/docrender/print"
	"github.com/npillmayer/pagelayout/paint"
	"tytui/demo"
)

type paintedGlyph struct {
	Font   [2]string
	Matrix [6]float64
	Code   string
	Ink    [3]float64
}
type paintedRect struct {
	Geometry [4]float64
	Ink      [3]float64
}
type rewrittenPageEvidence struct {
	Size   [2]float64
	Glyphs []paintedGlyph
	Rects  []paintedRect
}

// Compare exact positioned glyph output and decoration independently of PDF
// object numbering or compression. No semantic-text extraction is involved.
func rewriteEvidence(t *testing.T, data []byte) []rewrittenPageEvidence {
	t.Helper()
	document, err := reader.ParseWithOptions(data, reader.ReadOptions{Strictness: reader.StrictnessStrict})
	if err != nil {
		t.Fatal(err)
	}
	var pages []rewrittenPageEvidence
	for i := 0; i < document.PageCount(); i++ {
		page, err := document.Page(i)
		if err != nil {
			t.Fatal(err)
		}
		stream, err := page.ContentStream()
		if err != nil {
			t.Fatal(err)
		}
		evidence := rewrittenPageEvidence{Size: [2]float64{page.Width, page.Height}}
		var ink [3]float64
		var font [2]string
		var matrix [6]float64
		for _, op := range reader.ParseContentStream(stream) {
			switch op.Operator {
			case "rg":
				for j := range ink {
					ink[j] = number(t, op.Operands[j])
				}
			case "Tf":
				for j := range font {
					font[j] = op.Operands[j].Value
				}
			case "Tm":
				for j := range matrix {
					matrix[j] = number(t, op.Operands[j])
				}
			case "Tj":
				evidence.Glyphs = append(evidence.Glyphs, paintedGlyph{Font: font, Matrix: matrix, Code: op.Operands[0].Value, Ink: ink})
			case "re":
				r := paintedRect{Ink: ink}
				for j := range r.Geometry {
					r.Geometry[j] = number(t, op.Operands[j])
				}
				evidence.Rects = append(evidence.Rects, r)
			}
		}
		pages = append(pages, evidence)
	}
	if bytes.Contains(data, []byte("/ToUnicode")) || bytes.Contains(data, []byte("/ActualText")) {
		t.Fatal("rewrite added semantic text")
	}
	return pages
}

func TestRewriteBothExamplesPreservesPositionedOutput(t *testing.T) {
	for _, example := range []struct {
		name string
		opts demo.PDFOptions
	}{
		{"embedded", demo.PDFOptions{FontFile: fixtureFont}},
		{"notebook", demo.PDFOptions{
			HTMLFile: "testdata/notebook/content.html", TemplateFile: "testdata/notebook/pages.html",
			CSSFile: "testdata/notebook/content.css", TemplateCSSFile: "testdata/notebook/pages.css",
			FontsFile: "testdata/notebook/fonts.yaml",
		}},
	} {
		t.Run(example.name, func(t *testing.T) {
			data, summary, err := demo.RenderPDF(t.Context(), example.opts)
			if err != nil {
				t.Fatal(err)
			}
			baseline := rewriteEvidence(t, data)
			if summary.Pages != 2 || summary.AtomicBoxes != 2 || summary.ContinuedFragments != 4 {
				t.Fatal("example coverage changed", summary)
			}
			for _, mode := range []string{"suppress", "recolor", "both"} {
				t.Run(mode, func(t *testing.T) {
					opts := example.opts
					opts.SuppressBackgrounds = mode != "recolor"
					ink := color.NRGBA{R: 32, G: 64, B: 96, A: 255}
					if mode != "suppress" {
						opts.TextColor = &ink
					}
					changed, gotSummary, err := demo.RenderPDF(t.Context(), opts)
					if err != nil {
						t.Fatal(err)
					}
					if gotSummary != summary || bytes.Equal(data, changed) {
						t.Fatal("rewrite changed selection or failed to change paint", gotSummary)
					}
					pages := rewriteEvidence(t, changed)
					if len(pages) != len(baseline) {
						t.Fatal("page count changed")
					}
					for i, got := range pages {
						want := baseline[i]
						if got.Size != want.Size || len(got.Glyphs) != len(want.Glyphs) {
							t.Fatal("page size or glyph count changed")
						}
						for j, glyph := range got.Glyphs {
							if opts.TextColor != nil {
								assertColor(t, glyph.Ink, [3]float64{32.0 / 255, 64.0 / 255, 96.0 / 255})
								glyph.Ink = want.Glyphs[j].Ink
							}
							if glyph != want.Glyphs[j] {
								t.Fatalf("page %d glyph %d changed font, GID, position or order", i+1, j)
							}
						}
						if !opts.SuppressBackgrounds {
							if !reflect.DeepEqual(got.Rects, want.Rects) {
								t.Fatal("text recoloring changed decoration")
							}
							continue
						}
						if len(got.Rects) == 0 || len(got.Rects) >= len(want.Rects) {
							t.Fatal("suppression lost all borders or kept all backgrounds")
						}
						// Retained borders must be an unchanged ordered subsequence.
						next := 0
						for _, rect := range got.Rects {
							for next < len(want.Rects) && want.Rects[next] != rect {
								next++
							}
							if next == len(want.Rects) {
								t.Fatal("suppression inserted, moved, reordered or recolored decoration")
							}
							next++
							if rect.Geometry == ([4]float64{0, 0, 480, 660}) {
								t.Fatal("page background survived suppression")
							}
						}
					}
				})
			}
		})
	}
}

func TestRewritePrecedesPDFValidation(t *testing.T) {
	ink := color.NRGBA{A: 255}
	for _, tc := range []struct {
		name, css          string
		template, suppress bool
	}{
		{"page", ".page {background-color:rgba(0,0,0,0.5)}", true, true},
		{"frame", ".main {background-color:rgba(0,0,0,0.5)}", true, true},
		{"box", ".story {background-color:rgba(0,0,0,0.5)}", false, true},
		{"text", "p {color:rgba(0,0,0,0.5)!important}", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "paint.css")
			writeInput(t, file, tc.css)
			opts := demo.PDFOptions{FontFile: fixtureFont, SuppressBackgrounds: tc.suppress}
			if tc.template {
				opts.TemplateCSSFile = file
			} else {
				opts.CSSFile = file
			}
			if !tc.suppress {
				opts.TextColor = &ink
			}
			data, summary, err := demo.RenderPDF(t.Context(), opts)
			if err != nil || summary.Pages != 2 || len(data) == 0 {
				t.Fatal("rewritten paint still rejected by PDF", summary, err)
			}
		})
	}
}

func TestRewriteFailuresPublishNoPDF(t *testing.T) {
	partial := color.NRGBA{A: 128}
	data, summary, err := demo.RenderPDF(t.Context(), demo.PDFOptions{FontFile: fixtureFont, SuppressBackgrounds: true, TextColor: &partial})
	if data != nil || summary.Pages != 0 || !errors.Is(err, print.ErrUnsupported) || !errors.Is(err, pdf.ErrUnsupported) || !strings.Contains(err.Error(), "replay page 1") {
		t.Fatal("unsupported rewritten paint published PDF or lost replay cause", summary, err)
	}
	file := filepath.Join(t.TempDir(), "invalid-border.css")
	writeInput(t, file, ".story {border-top-color:#ff0000}")
	data, summary, err = demo.RenderPDF(t.Context(), demo.PDFOptions{FontFile: fixtureFont, CSSFile: file, SuppressBackgrounds: true, TextColor: &partial})
	var traversal *paint.Error
	if data != nil || summary.Pages != 0 || !errors.As(err, &traversal) || !strings.Contains(err.Error(), "capture page 1") {
		t.Fatal("rewrite bypassed capture validation", summary, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	data, _, err = demo.RenderPDF(ctx, demo.PDFOptions{FontFile: fixtureFont, SuppressBackgrounds: true, TextColor: &partial})
	if data != nil || !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation published output", err)
	}
}
