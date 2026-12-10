package demo_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	box "github.com/npillmayer/css-box-layout/layout"
	"github.com/npillmayer/typography/render"
	renderot "github.com/npillmayer/typography/render/adapter/opentype"

	"tytui/demo"
	"tytui/documentlayout"
)

func TestGFMTableProof(t *testing.T) {
	const base = "testdata/tables/"
	wide, err := demo.RenderTableSVG(t.Context(), base+"table.md", base+"table.css", base+"fonts.yaml", 460)
	if err != nil {
		t.Fatal(err)
	}
	geometry := wide.Result.Geometry()
	narrow, err := demo.RenderTableSVG(t.Context(), base+"table.md", base+"table.css", base+"fonts.yaml", 300)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(wide.Result.Geometry(), geometry) {
		t.Fatal("resize changed prior geometry")
	}
	wideTable, narrowTable := wide.Result.Document().Root().Children[0], narrow.Result.Document().Root().Children[0]
	if wideTable.Box != box.BoxTable || narrowTable.Box != box.BoxTable {
		t.Fatal("no normalized table")
	}
	if geometry[wideTable.BoxID].Frame.W != 460 || narrow.Result.Geometry()[narrowTable.BoxID].Frame.W != 300 ||
		narrow.Result.Geometry()[narrowTable.BoxID].Frame.H <= geometry[wideTable.BoxID].Frame.H {
		t.Fatal("width change did not wrap the shared grid")
	}
	for _, proof := range []*demo.TableProof{wide, narrow} {
		if len(proof.Result.Groups()) != 15 || len(proof.Outline.Leaves) != 1 || strings.Contains(string(proof.HTML), "DISCARDED") {
			t.Fatal("GFM padding/truncation/image behavior", len(proof.Result.Groups()))
		}
		if !bytes.Contains(proof.HTML, []byte("text-align:center")) || !bytes.Contains(proof.HTML, []byte("<em>emphasis</em>")) || !bytes.Contains(proof.HTML, []byte("<code>code</code>")) {
			t.Fatal("lost GFM inline or alignment syntax", string(proof.HTML))
		}
		g := proof.Result.Groups()
		for i, group := range g {
			cell, _ := proof.Result.Group(group.GroupID)
			if cell.Input.OwnerID != group.OwnerID || cell.Input.Paragraph.Locator.DocumentID == "" {
				t.Fatal("lost cell ownership")
			}
			// Goldmark pads a short row with empty td nodes without alignment
			// attributes. There is no text in those cells to align.
			if i != 10 && i != 11 && cell.Input.Paragraph.TextAlign != []string{"left", "center", "right"}[i%3] {
				t.Fatal("lost column alignment", i)
			}
			if i == 10 || i == 11 {
				if cell.Input.Text != "" || len(cell.Paragraph.VList.Lines()) != 0 {
					t.Fatal("short GFM row not padded with empty cells")
				}
			}
			if i < 3 && cell.Input.Paragraph.Style.Weight != 700 {
				t.Fatal("header lost bold typography")
			}
		}
		if image := proof.Outline.Leaves[0]; image.Content.W != 36 || image.Content.H != 18 || image.Image.Info().Width != 48 {
			t.Fatal("image was not explicitly sized before projection", image)
		}
		for _, glyph := range proof.Outline.Glyphs {
			if len(glyph.Sources) == 0 {
				t.Fatal("glyph lost decoded HTML provenance")
			}
		}
	}
	for path, node := range map[string]string{"fonts/GentiumPlus-Bold.ttf": "/th[", "fonts/GentiumPlus-Italic.ttf": "/em["} {
		data, err := os.ReadFile(base + path)
		if err != nil {
			t.Fatal(err)
		}
		want, found := fmt.Sprintf("%x", sha256.Sum256(data)), false
		for _, glyph := range wide.Outline.Glyphs {
			for _, source := range glyph.Sources {
				if strings.Contains(source.Locator.Path, node) {
					found = true
					if glyph.FaceSHA256 != want {
						t.Fatal("font substitution", node, glyph.FaceSHA256, want)
					}
				}
			}
		}
		if !found {
			t.Fatal("missing styled source", node)
		}
	}
	renderer := renderot.New()
	var again bytes.Buffer
	if err := documentlayout.WriteSVG(&again, wide.Result, render.Services{Backend: renderer, Identity: renderer}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again.Bytes(), wide.SVG) {
		t.Fatal("later render changed retained output")
	}
}

func TestGFMTableRawHTMLRejected(t *testing.T) {
	p := filepath.Join(t.TempDir(), "raw.md")
	if err := os.WriteFile(p, []byte("| A |\n| --- |\n| <b>raw</b> |\n"), 0644); err != nil {
		t.Fatal(err)
	}
	proof, err := demo.RenderTableSVG(t.Context(), p, "testdata/tables/table.css", "testdata/tables/fonts.yaml", 300)
	if proof != nil || err == nil || !strings.Contains(err.Error(), "raw HTML") {
		t.Fatal("raw HTML silently omitted", err)
	}
}
