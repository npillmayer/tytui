package demo_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/npillmayer/docrender/pdf"
	"github.com/npillmayer/docrender/print"
	"github.com/npillmayer/pagelayout/paint"

	"tytui/demo"
)

// Partial alpha is representable by the neutral adapters but rejected by the
// PDF target. These failures must keep the neutral and backend causes through
// traversal and delivery, and must never publish partial document bytes.
func TestNeutralTargetFailuresPublishNoBytes(t *testing.T) {
	for _, tc := range []struct {
		name, css, context string
		template           bool
	}{
		{"page", ".page {background-color:rgba(0,0,0,0.5)}", "decoration page", true},
		{"frame", ".main {background-color:rgba(0,0,0,0.5)}", "decoration frame", true},
		{"box", ".story {background-color:rgba(0,0,0,0.5)}", "decoration box", false},
		{"glyphs", "p {color:rgba(0,0,0,0.5)!important}", "glyph range", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "paint.css")
			writeInput(t, path, tc.css)
			opts := demo.PDFOptions{FontFile: fixtureFont, CSSFile: path}
			if tc.template {
				opts.CSSFile, opts.TemplateCSSFile = "", path
			}
			data, _, err := demo.RenderPDF(context.Background(), opts)
			var traversal *paint.Error
			if data != nil || !errors.Is(err, print.ErrUnsupported) || !errors.Is(err, pdf.ErrUnsupported) ||
				!errors.As(err, &traversal) || !strings.Contains(err.Error(), "operation 0") || !strings.Contains(err.Error(), tc.context) {
				t.Fatalf("neutral target failure: %d bytes, %v", len(data), err)
			}
		})
	}
}
