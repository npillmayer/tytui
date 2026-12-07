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
	"image/color"
	"os"
	"strings"

	"github.com/npillmayer/css-box-layout/layout"
	pgprint "github.com/npillmayer/docrender/adapter/pagelayout"
	typrint "github.com/npillmayer/docrender/adapter/typography"
	"github.com/npillmayer/docrender/pdf"
	"github.com/npillmayer/docrender/print"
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

	"tytui/fontselection"
)

//go:embed testdata/two-page.html
var twoPageHTML string

//go:embed testdata/two-page-template.html
var twoPageTemplate string

// PDFSummary describes the selected output, not trial pagination alternatives.
// Pages counts successful PDF replays. Other counts describe material visited
// during capture and may include a page whose capture, rewrite or replay failed.
type PDFSummary struct {
	Pages, Glyphs, AtomicBoxes, ContinuedFragments, Markers int
}

// PDFOptions selects local inputs and optional print paint. Paths are relative to the working
// directory. Empty HTMLFile and TemplateFile independently select the embedded
// example. Set exactly one of FontFile (one local static TrueType font) or
// FontsFile (tycli's YAML font mapping). Paths inside a mapping resolve against
// its directory; family/weight/slant rules and coverage fallbacks are explicit.
// CSSFile and TemplateCSSFile optionally add one author stylesheet after the
// corresponding input's embedded styles. Pagelayout owns the normal CSS cascade.
// These paths are also relative to the working directory. Linked resources are
// not fetched, and the font path is not relative to either HTML input file.
//
// SuppressBackgrounds removes page, frame and box background fills after capture,
// retaining borders and markers. TextColor optionally replaces glyph and marker
// paint; nil preserves captured colors. The color is copied before processing inputs.
// Both options leave geometry, glyph order and selected-page counts unchanged.
// PDF paint support remains a replay check (currently opaque or transparent).
type PDFOptions struct {
	// LossPolicy optionally supplies existing pagelayout scoring weights for a
	// controlled experiment. Nil preserves the library's default scoring.
	LossPolicy          *pagelayout.LossPolicy
	FontFile            string
	FontsFile           string
	HTMLFile            string
	TemplateFile        string
	CSSFile             string
	TemplateCSSFile     string
	SuppressBackgrounds bool
	TextColor           *color.NRGBA
}

// RenderPDF runs HTML content and a page-template collection through preparation,
// pagination, selected-page delivery, paint traversal and PDF serialization.
// Both embedded inputs without added CSS retain the two-page example check,
// tuned for the sibling Gentium Plus Regular fixture. With an HTML, template or
// CSS file supplied, pagelayout determines the page count. No font discovery or
// implicit substitution occurs; coverage fallback uses only the named fonts.
//
// Preparation closes before painting starts. Glyph selection, order, foreground
// paint and atomic anchors come from the existing typography pipeline. The demo
// places no glyphs or boxes itself and adds no semantic text or display list.
// Neutral decoration and typography adapters feed print.CapturePage. Each complete
// captured page optionally passes through print.Rewrite for background suppression
// and text recoloring, then print.ReplayPage submits it as one PDF validation batch.
// The PDF destination is created after capture and rewriting succeed, before
// capturing the next page. Disabled rewrite options preserve the default output.
// It returns complete bytes only after successful delivery. Input files are read
// and closed during the call; the caller owns destination I/O. Input or rendering
// failure returns no PDF bytes, and never falls back to an embedded input.
func RenderPDF(ctx context.Context, opts PDFOptions) (data []byte, summary PDFSummary, err error) {
	if ctx == nil {
		return nil, summary, fmt.Errorf("demo: context required")
	}
	if (opts.FontFile == "") == (opts.FontsFile == "") {
		return nil, summary, fmt.Errorf("demo: select exactly one of FontFile or FontsFile")
	}
	if err = ctx.Err(); err != nil {
		return nil, summary, err
	}
	rewrite := pdfTransform(opts)
	html, err := readPDFInput(opts.HTMLFile, twoPageHTML)
	if err != nil {
		return nil, summary, fmt.Errorf("demo content: %w", err)
	}
	pageTemplate, err := readPDFInput(opts.TemplateFile, twoPageTemplate)
	if err != nil {
		return nil, summary, fmt.Errorf("demo template: %w", err)
	}
	contentOptions := content.LoadOptions{SourceName: opts.HTMLFile}
	if opts.CSSFile != "" {
		css, err := readPDFInput(opts.CSSFile, "")
		if err != nil {
			return nil, summary, fmt.Errorf("demo content CSS: %w", err)
		}
		contentOptions.Stylesheets = []content.Stylesheet{{SourceName: opts.CSSFile, CSS: css}}
	}
	templateOptions := template.LoadOptions{SourceName: opts.TemplateFile}
	if opts.TemplateCSSFile != "" {
		css, err := readPDFInput(opts.TemplateCSSFile, "")
		if err != nil {
			return nil, summary, fmt.Errorf("demo template CSS: %w", err)
		}
		templateOptions.Stylesheets = []template.Stylesheet{{SourceName: opts.TemplateCSSFile, CSS: css}}
	}
	request := &fontselection.Request{Settings: fontselection.Settings{
		DefaultPath: opts.FontFile, Size: 12 * dimen.BP,
	}}
	if opts.FontsFile != "" {
		request, err = fontselection.LoadMapping(opts.FontsFile)
		if err != nil {
			return nil, summary, fmt.Errorf("demo fonts: %w", err)
		}
	}
	selection, err := fontselection.Prepare(ctx, request)
	if err != nil {
		return nil, summary, fmt.Errorf("demo fonts: %w", err)
	}
	mapper, err := glyphing.NewStyleMapper(selection.Fonts, glyphot.Services{})
	if err != nil {
		return nil, summary, err
	}
	backend, err := prep.New(prep.Config{Resolver: mapper,
		NewShaper: func() (contracts.StreamingShaper, error) { return glyphot.NewStream(64) },
	})
	if err != nil {
		return nil, summary, err
	}
	source, err := content.Load(strings.NewReader(html), contentOptions)
	if err != nil {
		return nil, summary, fmt.Errorf("demo content: %w", err)
	}
	catalog, err := template.Load(strings.NewReader(pageTemplate), templateOptions)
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
		Policy: opts.LossPolicy,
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
	if opts.HTMLFile == "" && opts.TemplateFile == "" && opts.CSSFile == "" && opts.TemplateCSSFile == "" && pageCount != 2 {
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
			pageNumber := summary.Pages + 1
			captured, err := print.CapturePage(ctx, .75*float64(info.Width), .75*float64(info.Height),
				func(target print.Target) error {
					decorations := pgprint.Decorations(target)
					drawMarker := decorations.Marker
					decorations.Marker = func(m content.PlacedMarker, rect layout.Rect) error {
						summary.Markers++
						return drawMarker(m, rect)
					}
					drawGlyphs := typrint.FragmentGlyphs(target)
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
					return paintty.WalkPage(ctx, selectedPage, orderer, decorations,
						func(result *render.FragmentResult, glyphs render.IndexRange, x, y float64) error {
							summary.Glyphs += glyphs.End - glyphs.Start
							return drawGlyphs(result, glyphs, x, y)
						})
				})
			if err != nil {
				return fmt.Errorf("capture page %d: %w", pageNumber, err)
			}
			if rewrite != nil {
				captured, err = print.Rewrite(ctx, captured, rewrite)
				if err != nil {
					return fmt.Errorf("rewrite page %d: %w", pageNumber, err)
				}
			}
			width, height := captured.Size()
			page, err := document.AddPage(width, height)
			if err != nil {
				return fmt.Errorf("PDF page %d: %w", pageNumber, err)
			}
			if err := print.ReplayPage(ctx, captured, page); err != nil {
				return fmt.Errorf("replay page %d: %w", pageNumber, err)
			}
			summary.Pages++
			return nil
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

func readPDFInput(path, embedded string) (string, error) {
	if path == "" {
		return embedded, nil
	}
	data, err := os.ReadFile(path)
	return string(data), err
}
