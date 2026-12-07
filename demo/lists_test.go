package demo_test

import (
	"bytes"
	"context"
	"errors"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlos7ags/folio/reader"
	"github.com/npillmayer/css-box-layout/layout"
	"github.com/npillmayer/pagelayout"
	"github.com/npillmayer/pagelayout/content"
	"tytui/demo"
)

func TestMarkerlessListPDFMatchesOrdinaryBlocks(t *testing.T) {
	input, err := os.ReadFile("testdata/markerless-list.html")
	if err != nil {
		t.Fatal(err)
	}
	data, summary, err := demo.RenderPDF(context.Background(), demo.PDFOptions{FontFile: fixtureFont, HTMLFile: "testdata/markerless-list.html"})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Pages != 1 || summary.Glyphs == 0 || summary.AtomicBoxes != 0 {
		t.Fatalf("unexpected list proof: %+v", summary)
	}
	blocks := strings.NewReplacer("<ul", "<div", "</ul>", "</div>", "<li", "<div", "</li>", "</div>").Replace(string(input))
	path := filepath.Join(t.TempDir(), "blocks.html")
	writeInput(t, path, blocks)
	control, controlSummary, err := demo.RenderPDF(context.Background(), demo.PDFOptions{FontFile: fixtureFont, HTMLFile: path})
	if err != nil || controlSummary != summary || !bytes.Equal(data, control) {
		t.Fatal("markerless list changed retained PDF geometry, glyphs or paint", err)
	}
	writeInput(t, path, strings.Replace(string(input), "list-style: none", "list-style: decimal", 1))
	failed, _, err := demo.RenderPDF(context.Background(), demo.PDFOptions{FontFile: fixtureFont, HTMLFile: path})
	var detail *content.LoadError
	if failed != nil || !errors.As(err, &detail) {
		t.Fatalf("unsupported counter accepted: %d bytes, %v", len(failed), err)
	}
}

func TestOutsideListPDFRetainedMarkers(t *testing.T) {
	opts := demo.PDFOptions{FontFile: fixtureFont, HTMLFile: "testdata/outside-list.html", TemplateFile: "testdata/outside-list-template.html"}
	for _, recolor := range []bool{false, true} {
		if recolor {
			ink := color.NRGBA{B: 255, A: 255}
			opts.TextColor, opts.SuppressBackgrounds = &ink, true
		}
		data, summary, err := demo.RenderPDF(t.Context(), opts)
		if err != nil {
			t.Fatal(err)
		}
		if summary.Pages < 2 || summary.Markers != 6 || summary.ContinuedFragments == 0 {
			t.Fatal(summary)
		}
		doc, err := reader.ParseWithOptions(data, reader.ReadOptions{Strictness: reader.StrictnessStrict})
		if err != nil {
			t.Fatal(err)
		}
		curves, strokes := 0, 0
		for i := 0; i < doc.PageCount(); i++ {
			page, err := doc.Page(i)
			if err != nil {
				t.Fatal(err)
			}
			stream, err := page.ContentStream()
			if err != nil {
				t.Fatal(err)
			}
			for _, op := range reader.ParseContentStream(stream) {
				switch op.Operator {
				case "c":
					curves++
				case "S":
					strokes++
				}
			}
		}
		// Three discs and two outlined circles, four cubic segments each.
		if curves != 20 || strokes != 2 {
			t.Fatalf("missing/repeated geometric markers: %d curves, %d strokes", curves, strokes)
		}
	}
}

func TestInsideListPDFRetainedMarkers(t *testing.T) {
	opts := demo.PDFOptions{FontFile: fixtureFont, HTMLFile: "testdata/inside-list.html", TemplateFile: "testdata/outside-list-template.html"}
	for _, recolor := range []bool{false, true} {
		if recolor {
			ink := color.NRGBA{B: 255, A: 255}
			opts.TextColor, opts.SuppressBackgrounds = &ink, true
		}
		data, summary, err := demo.RenderPDF(t.Context(), opts)
		if err != nil {
			t.Fatal(err)
		}
		if summary.Pages < 2 || summary.Markers != 7 || summary.ContinuedFragments == 0 {
			t.Fatal(summary)
		}
		doc, err := reader.ParseWithOptions(data, reader.ReadOptions{Strictness: reader.StrictnessStrict})
		if err != nil {
			t.Fatal(err)
		}
		curves, strokes := 0, 0
		for i := 0; i < doc.PageCount(); i++ {
			page, err := doc.Page(i)
			if err != nil {
				t.Fatal(err)
			}
			stream, err := page.ContentStream()
			if err != nil {
				t.Fatal(err)
			}
			for _, op := range reader.ParseContentStream(stream) {
				switch op.Operator {
				case "c":
					curves++
				case "S":
					strokes++
				}
			}
		}
		// Four discs and two outlined circles, four cubic segments each.
		if curves != 24 || strokes != 2 {
			t.Fatalf("missing/repeated geometric markers: %d curves, %d strokes", curves, strokes)
		}
	}
}

func TestInsideMarkerOnlyFrameAndWiderSuffix(t *testing.T) {
	data, summary, err := demo.RenderPDF(t.Context(), demo.PDFOptions{FontFile: fixtureFont, HTMLFile: "testdata/inside-prefix.html", TemplateFile: "testdata/inside-prefix-template.html", LossPolicy: &pagelayout.LossPolicy{Page: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Pages != 1 || summary.Markers != 1 || summary.ContinuedFragments == 0 || summary.Glyphs == 0 {
		t.Fatal(summary)
	}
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
	curves := 0
	for _, op := range reader.ParseContentStream(stream) {
		if op.Operator == "c" {
			curves++
		}
	}
	if curves != 4 {
		t.Fatal("marker duplicated on resumed suffix", curves)
	}
}

func TestListMarkerRTLPDFAdmission(t *testing.T) {
	path := filepath.Join(t.TempDir(), "direction.html")
	for _, position := range []string{"inside", "outside"} {
		writeInput(t, path, `<body style="hyphens:none"><ul style="padding-left:24px;list-style:disc `+position+`"><li dir="rtl">abc</li></ul></body>`)
		data, summary, err := demo.RenderPDF(t.Context(), demo.PDFOptions{FontFile: fixtureFont, HTMLFile: path})
		var detail *content.LoadError
		if data != nil || summary != (demo.PDFSummary{}) || !errors.As(err, &detail) || !errors.Is(err, layout.ErrUnsupportedList) {
			t.Fatalf("unsupported RTL marker produced output: %+v, %v", summary, err)
		}
		if ds := detail.Diagnostics(); len(ds) != 1 || ds[0].Code != "profile.list-marker" || ds[0].CSS.Value != "rtl" || ds[0].Source.Name != path {
			t.Fatal("lost source diagnostic", ds)
		}
		for _, tc := range []struct {
			style, body string
			markers     int
		}{
			{"disc " + position, `<li dir="ltr"><bdi dir="rtl">abc</bdi></li>`, 1},
			{"none " + position, `<li dir="rtl">abc</li>`, 0},
		} {
			writeInput(t, path, `<body style="hyphens:none"><ul style="padding-left:24px;list-style:`+tc.style+`">`+tc.body+`</ul></body>`)
			data, summary, err := demo.RenderPDF(t.Context(), demo.PDFOptions{FontFile: fixtureFont, HTMLFile: path})
			if err != nil || len(data) == 0 || summary.Pages != 1 || summary.Markers != tc.markers || summary.Glyphs != 3 {
				t.Fatalf("supported direction failed: %+v, %v", summary, err)
			}
		}
	}
}
