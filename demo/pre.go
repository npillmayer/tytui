package demo

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"math"
	"os"
	"strings"

	"github.com/npillmayer/khipu/contracts"
	"github.com/npillmayer/khipu/dimen"
	"github.com/npillmayer/pagelayout/content"
	prep "github.com/npillmayer/pagelayout/preparation/typography"
	"github.com/npillmayer/typography/glyphing"
	glyphot "github.com/npillmayer/typography/glyphing/adapter/opentype"
	"github.com/npillmayer/typography/render"
	renderot "github.com/npillmayer/typography/render/adapter/opentype"
	"github.com/npillmayer/typography/style"

	"tytui/fontselection"
)

// PreProofBounds is a rectangle in receiver-relative CSS pixels. Float64 retains
// the sum of the CSS origin and local bounds without narrowing the translation.
// It describes allocation or source advances, not glyph ink.
type PreProofBounds struct{ X, Y, W, H float64 }

// PreProof is detached diagnostic evidence for a single pre paragraph. Allocation
// and TextBounds share the receiving rectangle's origin in CSS pixels. Outline
// and SVG use that same origin in big points (one CSS pixel is 0.75 big points).
// TextBounds includes preserved spaces but excludes right-skip slack, atomics and
// generated markers. No live preparation or fonts are needed to inspect or draw it.
type PreProof struct {
	SVG                    []byte
	Text                   string
	Allocation, TextBounds PreProofBounds
	Outline                render.ParagraphProof
}

// RenderPreSVG exercises public pagelayout preparation/fitting and its rendering
// bypass, then closes preparation before extracting retained outlines. Inputs are
// explicit local files. The SVG shows allocation/line guides and all text overflow;
// it is an experiment for one pre paragraph, not a document renderer. Its viewport
// expands to include overflow, unlike the finite PDF media used by RenderPDF.
func RenderPreSVG(ctx context.Context, fontFile, htmlFile string, width float32) (*PreProof, error) {
	if ctx == nil || fontFile == "" || htmlFile == "" || width < 0 || math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
		return nil, fmt.Errorf("pre proof requires context, local font/HTML files and finite width")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	source, err := os.ReadFile(htmlFile)
	if err != nil {
		return nil, err
	}
	doc, err := content.Load(bytes.NewReader(source), content.LoadOptions{SourceName: htmlFile})
	if err != nil {
		return nil, err
	}
	selection, err := fontselection.Prepare(ctx, &fontselection.Request{Settings: fontselection.Settings{DefaultPath: fontFile, Size: 12 * dimen.BP}})
	if err != nil {
		return nil, err
	}
	mapper, err := glyphing.NewStyleMapper(selection.Fonts, glyphot.Services{})
	if err != nil {
		return nil, err
	}
	backend, err := prep.New(prep.Config{Resolver: mapper, NewShaper: func() (contracts.StreamingShaper, error) { return glyphot.NewStream(64) }})
	if err != nil {
		return nil, err
	}
	p, session, err := content.Prepare(doc, backend)
	if err != nil {
		return nil, err
	}
	defer session.Close()
	if len(p.Groups()) != 1 {
		return nil, fmt.Errorf("pre proof requires exactly one paragraph")
	}
	input, _ := p.Input(p.Groups()[0].Group)
	if !input.AllowTextOverflow {
		return nil, fmt.Errorf("pre proof requires a pre owner")
	}
	f, err := content.NewFitter(p, session, doc.Residual().Root)
	if err != nil {
		return nil, err
	}
	choices, err := content.Fit(ctx, p, session, f, content.FitRequest{Width: width, Complete: true}, prep.FittingAdapter())
	if err != nil {
		return nil, err
	}
	if len(choices) != 1 || !choices[0].Complete() {
		return nil, fmt.Errorf("pre proof did not complete")
	}
	fragment := choices[0].Fragment()
	// This experiment's fixed proof frame has ample height; composition still
	// enforces all structural, owner-local and vertical checks.
	composed, err := content.ComposeFragments(width, 4096, []*content.FitFragment{fragment})
	if err != nil {
		return nil, err
	}
	if !composed.Fits {
		return nil, fmt.Errorf("pre proof exceeds its structural or vertical frame")
	}
	fragment = composed.Fragments[0]
	bundle, err := prep.InspectFragment(fragment)
	if err != nil {
		return nil, err
	}
	g, _ := bundle.Group(bundle.Groups()[0])
	placed := fragment.Paragraphs()[0]
	if err := session.Close(); err != nil {
		return nil, err
	}
	paint := make([]style.PaintSpan, len(g.Input.Paint))
	for i, s := range g.Input.Paint {
		c := s.Color
		paint[i] = style.PaintSpan{Start: s.Start, End: s.End, Paint: style.Paint{Color: fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)}}
	}
	renderer := renderot.New()
	proof, err := render.BuildFragmentProof(render.FragmentInput{Fragment: g.Paragraph, Text: g.Input.Text, Paint: paint}, render.Services{Backend: renderer, Identity: renderer})
	if err != nil {
		return nil, err
	}
	originX, originY := float64(g.X), float64(g.Y)
	x, y := .75*originX, .75*originY
	for i := range proof.Glyphs {
		proof.Glyphs[i].X += x
		proof.Glyphs[i].Y += y
	}
	for i := range proof.Lines {
		proof.Lines[i].X += x
		proof.Lines[i].Top += y
		proof.Lines[i].Baseline += y
	}
	proof.MinX += x
	proof.MaxX += x
	proof.MinY += y
	proof.MaxY += y
	out := &PreProof{
		Text:       g.Input.Text,
		Allocation: PreProofBounds{originX, originY, float64(placed.Extent.W), float64(placed.Extent.H)},
		TextBounds: PreProofBounds{originX + float64(placed.TextBounds.X), originY + float64(placed.TextBounds.Y),
			float64(placed.TextBounds.W), float64(placed.TextBounds.H)},
		Outline: *proof,
	}
	var svg strings.Builder
	fmt.Fprintf(&svg, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%.6f %.6f %.6f %.6f"><title>Retained preformatted paragraph</title><rect x="%.6f" y="%.6f" width="%.6f" height="%.6f" fill="white"/>`, proof.MinX-12, proof.MinY-12, proof.MaxX-proof.MinX+24, proof.MaxY-proof.MinY+24, proof.MinX-12, proof.MinY-12, proof.MaxX-proof.MinX+24, proof.MaxY-proof.MinY+24)
	fmt.Fprintf(&svg, `<rect id="allocation" x="%.6f" y="%.6f" width="%.6f" height="%.6f" fill="#eff6ff" stroke="#94a3b8" stroke-width="0.5"/>`, x, y, .75*float64(placed.Extent.W), .75*float64(placed.Extent.H))
	for i, l := range proof.Lines {
		fmt.Fprintf(&svg, `<path data-line="%d" d="M%.6f %.6f H%.6f" fill="none" stroke="#cbd5e1" stroke-width="0.25"/>`, i, l.X, l.Baseline, l.X+l.Width)
	}
	for _, g := range proof.Glyphs {
		fmt.Fprintf(&svg, `<path data-byte="%d" data-gid="%d" fill="%s" transform="translate(%.6f %.6f) scale(%.9f)" d="%s"/>`, g.SourceByte, g.GlyphID, html.EscapeString(g.Color), g.X, g.Y, g.Scale, html.EscapeString(g.Path))
	}
	svg.WriteString(`</svg>`)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out.SVG = []byte(svg.String())
	return out, nil
}
