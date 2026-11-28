// Package demo is tytui's playground for runnable examples that connect the
// typesetting modules. Library algorithms stay in their owning modules; these
// experiments supply fixtures, services and orchestration without requiring a TUI.
package demo

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"strings"

	"github.com/npillmayer/css-box-layout/layout"
	pgpdf "github.com/npillmayer/docrender/adapter/pagelayout"
	"github.com/npillmayer/docrender/pdf"
	"github.com/npillmayer/khipu/contracts"
	"github.com/npillmayer/khipu/dimen"
	"github.com/npillmayer/pagelayout"
	"github.com/npillmayer/pagelayout/content"
	paintty "github.com/npillmayer/pagelayout/paint/typography"
	prep "github.com/npillmayer/pagelayout/preparation/typography"
	"github.com/npillmayer/pagelayout/template"
	"github.com/npillmayer/typography/glyphing"
	glyphot "github.com/npillmayer/typography/glyphing/adapter/opentype"
	"github.com/npillmayer/typography/render"
	renderot "github.com/npillmayer/typography/render/adapter/opentype"
)

//go:embed testdata/two-page.html
var twoPageHTML string

//go:embed testdata/two-page-template.html
var twoPageTemplate string

// PDFSummary describes the selected output, not trial pagination alternatives.
type PDFSummary struct {
	Pages, Glyphs, AtomicBoxes, ContinuedFragments int
}

// TwoPagePDF runs the embedded HTML/template fixture through preparation,
// pagination, selected-page delivery, paint traversal and PDF serialization.
// fontFile is an explicit local static TrueType font; the example is tuned for
// the sibling Gentium Plus Regular fixture. No font discovery or fallback occurs.
//
// Preparation closes before painting starts. Glyph selection, order, foreground
// paint and atomic anchors come from the existing typography pipeline. The demo
// places no glyphs or boxes itself and adds no semantic text or display list.
// It returns complete bytes only after successful two-page delivery. The caller
// owns destination I/O; changing the fixture or font may change its pagination.
func TwoPagePDF(ctx context.Context, fontFile string) (data []byte, summary PDFSummary, err error) {
	if ctx == nil || fontFile == "" {
		return nil, summary, fmt.Errorf("demo: context and explicit font file required")
	}
	fonts := glyphot.Services{}
	face, err := fonts.Load(ctx, fontFile, nil)
	if err != nil {
		return nil, summary, fmt.Errorf("demo font: %w", err)
	}
	mapper, err := glyphing.NewStyleMapper(glyphing.SelectedFonts{
		Default: face.Resource.ID(), Size: 12 * dimen.BP,
		Faces: []glyphing.FaceEntry{face},
	}, fonts)
	if err != nil {
		return nil, summary, err
	}
	backend, err := prep.New(prep.Config{Resolver: mapper,
		NewShaper: func() (contracts.StreamingShaper, error) { return glyphot.NewStream(64) },
	})
	if err != nil {
		return nil, summary, err
	}
	source, err := content.Load(strings.NewReader(twoPageHTML), content.LoadOptions{})
	if err != nil {
		return nil, summary, fmt.Errorf("demo content: %w", err)
	}
	catalog, err := template.Load(strings.NewReader(twoPageTemplate), template.LoadOptions{})
	if err != nil {
		return nil, summary, fmt.Errorf("demo template: %w", err)
	}
	plan, err := pagelayout.Plan(source)
	if err != nil {
		return nil, summary, err
	}
	prepared, session, err := content.Prepare(source, backend)
	if err != nil {
		return nil, summary, fmt.Errorf("demo preparation: %w", err)
	}
	sessionClosed := false
	defer func() {
		if sessionClosed {
			return
		}
		if closeErr := session.Close(); closeErr != nil {
			data = nil
			err = errors.Join(err, closeErr)
		}
	}()
	run, err := pagelayout.NewPagination(pagelayout.PaginationConfig{
		Plan: plan, Catalog: catalog, Prepared: prepared, Session: session,
		Fitter: prep.FittingAdapter(),
	})
	if err != nil {
		return nil, summary, err
	}
	selected, err := run.Paginate(ctx, run.InitialState())
	if err != nil {
		return nil, summary, fmt.Errorf("demo pagination: %w", err)
	}
	if !selected.Complete() {
		return nil, summary, fmt.Errorf("demo pagination is incomplete")
	}
	pageCount := 0
	for _, span := range selected.Spans() {
		pageCount += len(span.Selected().Pages())
	}
	if pageCount != 2 {
		return nil, summary, fmt.Errorf("demo fixture selected %d pages; expected two", pageCount)
	}
	err = session.Close()
	sessionClosed = true
	if err != nil {
		return nil, summary, fmt.Errorf("demo close preparation: %w", err)
	}

	var document pdf.Document
	orderer := renderot.New()
	for _, span := range selected.Spans() {
		_, err = span.Selected().Shipout(ctx, func(selectedPage *pagelayout.Page) error {
			info := selectedPage.Info()
			page, err := document.AddPage(.75*float64(info.Width), .75*float64(info.Height))
			if err != nil {
				return err
			}
			decorations := pgpdf.PDFDecorations(page)
			drawBox := decorations.Box
			decorations.Box = func(box content.FitContainer, rect layout.Rect) error {
				if info, ok := box.Box.Info(); ok && info.Kind == layout.BoxInlineBlock {
					summary.AtomicBoxes++
				}
				if !box.First || !box.Last {
					summary.ContinuedFragments++
				}
				return drawBox(box, rect)
			}
			err = paintty.WalkPage(ctx, selectedPage, orderer, decorations,
				func(result *render.FragmentResult, glyphs render.IndexRange, x, y float64) error {
					summary.Glyphs += glyphs.End - glyphs.Start
					return page.PaintFragmentGlyphs(result, glyphs, x, y)
				})
			if err == nil {
				summary.Pages++
			}
			return err
		})
		if err != nil {
			return nil, summary, fmt.Errorf("demo delivery: %w", err)
		}
	}
	if err = ctx.Err(); err != nil {
		return nil, summary, err
	}
	var output bytes.Buffer
	if _, err = document.WriteTo(&output); err != nil {
		return nil, summary, err
	}
	if err = ctx.Err(); err != nil {
		return nil, summary, err
	}
	return output.Bytes(), summary, nil
}
