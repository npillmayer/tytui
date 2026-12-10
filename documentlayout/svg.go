package documentlayout

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"

	"github.com/npillmayer/typography/render"
)

// WriteSVG writes a diagnostic of retained border/content boxes, baselines and
// glyph outlines. Coordinates use big points; text/font binaries are not embedded.
// Local images embed retained validated bytes as data URIs, without source I/O.
// Proof construction completes before writing anything; writer failures can still
// leave partial bytes at the destination. This is not a document replay format.
func WriteSVG(w io.Writer, result *Result, services render.Services) error {
	if w == nil {
		return invalid("document proof requires a writer")
	}
	p, err := BuildProof(result, services)
	if err != nil {
		return err
	}
	return writeProofSVG(w, p)
}

func writeProofSVG(w io.Writer, p *Proof) error {
	return writeDecoratedProofSVG(w, p, "")
}

func writeDecoratedProofSVG(w io.Writer, p *Proof, decoration string) error {
	// Finite bounds can still overflow when their span is computed. Validate
	// the completed padded viewport before serializing or writing any bytes;
	// preserve the existing operation order and never clamp retained geometry.
	viewport := ProofRect{p.MinX - 12, p.MinY - 12, p.MaxX - p.MinX + 24, p.MaxY - p.MinY + 24}
	if !finiteProof(viewport.X, viewport.Y, viewport.W, viewport.H) || viewport.W <= 0 || viewport.H <= 0 {
		return invalid("invalid SVG viewport")
	}
	var b bytes.Buffer
	escape := func(s string) string { var out bytes.Buffer; _ = xml.EscapeText(&out, []byte(s)); return out.String() }
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%.6f %.6f %.6f %.6f"><title>Retained document proof</title>`, viewport.X, viewport.Y, viewport.W, viewport.H)
	fmt.Fprintf(&b, `<rect x="%.6f" y="%.6f" width="%.6f" height="%.6f" fill="white"/>`, viewport.X, viewport.Y, viewport.W, viewport.H)
	b.WriteString(decoration)
	b.WriteString(`<g id="table-decoration">`)
	for _, d := range p.Decorations {
		r, c := d.Rect, d.Color
		fmt.Fprintf(&b, `<rect data-box="%d" x="%.6f" y="%.6f" width="%.6f" height="%.6f" fill="#%02x%02x%02x" fill-opacity="%.6f"/>`, d.BoxID, r.X, r.Y, r.W, r.H, c.R, c.G, c.B, float64(c.A)/255)
	}
	b.WriteString(`</g>`)
	b.WriteString(`<g id="boxes" fill="none" stroke-width="0.4">`)
	for _, box := range p.Boxes {
		f, c := box.Frame, box.Content
		fmt.Fprintf(&b, `<g data-box="%d" data-parent="%d"><rect x="%.6f" y="%.6f" width="%.6f" height="%.6f" stroke="#818cf8"/><rect x="%.6f" y="%.6f" width="%.6f" height="%.6f" stroke="#94a3b8" stroke-dasharray="2 2"/></g>`, box.BoxID, box.RelativeTo, f.X, f.Y, f.W, f.H, c.X, c.Y, c.W, c.H)
	}
	b.WriteString(`</g><g id="lines" fill="none" stroke="#cbd5e1" stroke-width="0.25">`)
	for _, l := range p.Lines {
		fmt.Fprintf(&b, `<g data-group="%d" data-owner="%d"><rect x="%.6f" y="%.6f" width="%.6f" height="%.6f"/><path d="M%.6f %.6f H%.6f"/></g>`, l.GroupID, l.OwnerID, l.X, l.Top, l.TargetWidth, l.Height, l.X, l.Baseline, l.X+l.Width)
	}
	b.WriteString(`</g><g id="atomics" fill="#818cf8">`)
	for _, a := range p.Atomics {
		fmt.Fprintf(&b, `<circle data-group="%d" data-owner="%d" data-box="%d" data-atomic="%d" data-node="%d" cx="%.6f" cy="%.6f" r="0.75"/>`, a.GroupID, a.OwnerID, a.BoxID, a.ID, a.Locator.NodeID, a.X, a.Y)
	}
	b.WriteString(`</g><g id="glyphs">`)
	writeGlyphPaths(&b, p.Glyphs)
	b.WriteString(`</g>`)
	if len(p.Leaves) > 0 {
		b.WriteString(`<g id="leaves">`)
		for _, leaf := range p.Leaves {
			c := leaf.Content
			if leaf.Image != nil {
				info := leaf.Image.Info()
				fmt.Fprintf(&b, `<image data-leaf="image" data-box="%d" data-node="%d" data-sha256="%s" x="%.6f" y="%.6f" width="%.6f" height="%.6f" preserveAspectRatio="none" href="data:%s;base64,%s"><title>%s</title></image>`, leaf.BoxID, leaf.Locator.NodeID, info.SHA256, c.X, c.Y, c.W, c.H, info.MIME, base64.StdEncoding.EncodeToString(leaf.Image.data), escape(leaf.Label))
				continue
			}
			fmt.Fprintf(&b, `<rect data-leaf="rectangle" data-box="%d" data-node="%d" x="%.6f" y="%.6f" width="%.6f" height="%.6f" fill="#f59e0b"><title>%s</title></rect>`, leaf.BoxID, leaf.Locator.NodeID, c.X, c.Y, c.W, c.H, escape(leaf.Label))
		}
		b.WriteString(`</g>`)
	}
	b.WriteString(`</svg>`)

	n, err := w.Write(b.Bytes())
	if err == nil && n != b.Len() {
		return io.ErrShortWrite
	}
	return err
}

// Shared by document diagnostics and the CLI proof; positions are already frozen.
func writeGlyphPaths(b *bytes.Buffer, glyphs []ProofGlyph) {
	escape := func(s string) string { var out bytes.Buffer; _ = xml.EscapeText(&out, []byte(s)); return out.String() }
	for _, g := range glyphs {
		fmt.Fprintf(b, `<path data-group="%d" data-owner="%d" data-line="%d" data-knot="%d" data-gid="%d" data-cluster="%d" data-byte="%d" data-font="%s" fill="%s" transform="translate(%.6f %.6f) scale(%.9f)" d="%s"/>`, g.GroupID, g.OwnerID, g.Line, g.Knot, g.GlyphID, g.Cluster, g.SourceByte, escape(g.FaceSHA256), escape(g.Color), g.X, g.Y, g.Scale, escape(g.Path))
	}
}
