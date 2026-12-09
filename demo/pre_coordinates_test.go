package demo_test

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"tytui/demo"
)

func TestPreProofReceiverCoordinates(t *testing.T) {
	for _, tc := range []struct {
		name, wrapper, text string
		x, y, textOffset    float64 // independently specified CSS-pixel origins
		width               float32
		overflow            bool
	}{
		{"padding", `<pre style="padding-left:12px;padding-top:8px">%s</pre>`, "A  A\nA  A", 12, 8, 0, 180, false},
		{"nested-signed-margin", `<div style="padding-left:20px;padding-top:10px"><pre style="margin-left:-5.5px;padding-left:2.25px;margin-top:3px;padding-top:4.5px">%s</pre></div>`, "A  A", 16.75, 17.5, 0, 180, false},
		{"overflow", `<pre style="padding-left:12px;padding-top:8px">%s</pre>`, strings.Repeat("A", 30), 12, 8, 0, 60, true},
		{"blank-lines", `<pre style="padding-left:12px;padding-top:8px">%s</pre>`, " \n\n", 12, 8, 0, 180, false},
		// The generated advance is 17px at font-size:20px. Its sum with the
		// fractional origin cannot be represented exactly as float32. The source
		// dimension parser quantizes .1/.2px to 4915/9830 units of 1/49152px;
		// the core publishes those used origins as float32 CSS coordinates.
		// This checks retained coordinates, not marker painting.
		{"fractional-local-offset", `<li style="white-space:pre;list-style-position:inside;padding-left:0.1px;padding-top:0.2px">%s</li>`, "A", float64(float32(4915.0 / 49152)), float64(float32(9830.0 / 49152)), 17, 180, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			run := func(name, markup string) *demo.PreProof {
				t.Helper()
				path := filepath.Join(dir, name+".html")
				if err := os.WriteFile(path, []byte(`<body style="hyphens:none;font-size:20px;color:red">`+markup+`</body>`), 0600); err != nil {
					t.Fatal(err)
				}
				proof, err := demo.RenderPreSVG(t.Context(), fixtureFont, path, tc.width)
				if err != nil {
					t.Fatal(err)
				}
				return proof
			}
			base := run("base", "<pre>"+html.EscapeString(tc.text)+"</pre>")
			got := run("placed", fmt.Sprintf(tc.wrapper, html.EscapeString(tc.text)))
			if float64(got.Allocation.X) != tc.x || float64(got.Allocation.Y) != tc.y {
				t.Fatal("unexpected receiver allocation origin", got.Allocation)
			}
			if float64(got.TextBounds.X) != tc.x+tc.textOffset || float64(got.TextBounds.Y) != tc.y || got.TextBounds.W != base.TextBounds.W || got.TextBounds.H != base.TextBounds.H {
				t.Fatal("text bounds must share receiver coordinates without narrowing", got.TextBounds, base.TextBounds)
			}
			if tc.overflow && got.TextBounds.X+got.TextBounds.W <= got.Allocation.X+got.Allocation.W {
				t.Fatal("translated text overflow disappeared", got.TextBounds, got.Allocation)
			}
			if got.Text != tc.text || len(got.Outline.Glyphs) != len(base.Outline.Glyphs) || len(got.Outline.Lines) != len(base.Outline.Lines) {
				t.Fatal("translation changed source or line/glyph coverage")
			}
			for i, glyph := range got.Outline.Glyphs {
				want := base.Outline.Glyphs[i]
				want.X += .75 * (tc.x + tc.textOffset)
				want.Y += .75 * tc.y
				// The generated prefix has its own knot; it does not change glyphs.
				want.Knot = glyph.Knot
				if glyph != want {
					t.Fatal("glyph translation, source or paint changed", glyph, want)
				}
			}
			for i, line := range got.Outline.Lines {
				want := base.Outline.Lines[i]
				if line.X != .75*tc.x || line.Top != want.Top+.75*tc.y || line.Baseline != want.Baseline+.75*tc.y || line.Height != want.Height {
					t.Fatal("line geometry does not share receiver coordinates", line, want)
				}
			}
			// SVG serialization is six decimal places; only this output-format
			// comparison permits half a decimal unit of rounding.
			decoder := xml.NewDecoder(bytes.NewReader(got.SVG))
			found := false
			for {
				token, err := decoder.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				element, ok := token.(xml.StartElement)
				if !ok || element.Name.Local != "rect" {
					continue
				}
				attrs := map[string]string{}
				for _, a := range element.Attr {
					attrs[a.Name.Local] = a.Value
				}
				if attrs["id"] != "allocation" {
					continue
				}
				found = true
				for name, want := range map[string]float64{"x": .75 * tc.x, "y": .75 * tc.y} {
					value, err := strconv.ParseFloat(attrs[name], 64)
					if err != nil || math.Abs(value-want) > .0000005 {
						t.Fatal("SVG allocation origin", name, value, want, err)
					}
				}
			}
			if !found {
				t.Fatal("missing SVG allocation guide")
			}
		})
	}
}
