package demo_test

import (
	"context"
	"errors"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/npillmayer/docrender/pdf"
	"github.com/npillmayer/docrender/print"
	"github.com/npillmayer/pagelayout/paint"

	"tytui/demo"
)

// Partial alpha is representable by the neutral adapters but rejected by the
// PDF target during replay, after the complete page has been captured. Errors
// identify page-wide operation indexes and never publish partial document bytes.
func TestReplayTargetFailuresPublishNoBytes(t *testing.T) {
	operation := regexp.MustCompile(`operation (\d+)`)
	for _, tc := range []struct {
		name, css string
		template  bool
	}{
		{"page", ".page {background-color:rgba(0,0,0,0.5)}", true},
		{"frame", ".main {background-color:rgba(0,0,0,0.5)}", true},
		{"box", ".story {background-color:rgba(0,0,0,0.5)}", false},
		{"glyphs", "p {color:rgba(0,0,0,0.5)!important}", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "paint.css")
			writeInput(t, path, tc.css)
			opts := demo.PDFOptions{FontFile: fixtureFont, CSSFile: path}
			if tc.template {
				opts.CSSFile, opts.TemplateCSSFile = "", path
			}
			data, summary, err := demo.RenderPDF(context.Background(), opts)
			var traversal *paint.Error
			if data != nil || !errors.Is(err, print.ErrUnsupported) || !errors.Is(err, pdf.ErrUnsupported) ||
				errors.As(err, &traversal) || !strings.Contains(err.Error(), "replay page 1") || summary.Pages != 0 || summary.Glyphs == 0 {
				t.Fatalf("replay target failure: %d bytes, %+v, %v", len(data), summary, err)
			}
			match := operation.FindStringSubmatch(err.Error())
			if len(match) != 2 {
				t.Fatal("missing page operation index", err)
			}
			index, _ := strconv.Atoi(match[1])
			if (index == 0) != (tc.name == "page") {
				t.Fatal("replay reported a callback-local operation index", err)
			}
		})
	}
}

func TestCaptureFailurePreservesTraversalCause(t *testing.T) {
	path := filepath.Join(t.TempDir(), "paint.css")
	writeInput(t, path, ".story {border-top-color:#ff0000}")
	data, summary, err := demo.RenderPDF(context.Background(), demo.PDFOptions{FontFile: fixtureFont, CSSFile: path})
	var traversal *paint.Error
	if data != nil || summary.Pages != 0 || !errors.Is(err, print.ErrUnsupported) || errors.Is(err, pdf.ErrUnsupported) ||
		!errors.As(err, &traversal) || !strings.Contains(err.Error(), "capture page 1") || !strings.Contains(err.Error(), "decoration box") {
		t.Fatalf("capture failure: %d bytes, %+v, %v", len(data), summary, err)
	}
}

func TestLaterReplayFailurePublishesNoEarlierPages(t *testing.T) {
	path := filepath.Join(t.TempDir(), "two-pages.html")
	writeInput(t, path, `<body style="hyphens:none"><p>First page.</p>`+
		`<p style="break-before:page;color:rgba(0,0,0,0.5)">Second page.</p></body>`)
	data, summary, err := demo.RenderPDF(context.Background(), demo.PDFOptions{FontFile: fixtureFont, HTMLFile: path})
	var traversal *paint.Error
	if data != nil || summary.Pages != 1 || !errors.Is(err, print.ErrUnsupported) || !errors.Is(err, pdf.ErrUnsupported) ||
		errors.As(err, &traversal) || !strings.Contains(err.Error(), "replay page 2") {
		t.Fatalf("late replay failure: %d bytes, %+v, %v", len(data), summary, err)
	}
}
