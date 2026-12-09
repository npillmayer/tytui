package documentlayout_test

import (
	"testing"

	"github.com/npillmayer/khipu"
	"github.com/npillmayer/khipu/dimen"
	"github.com/npillmayer/typography/glyphing/paragraph"
)

// This checks the source/geometry decision independently of the SVG snapshot.
// The 100px containing block loses 20px at the root and 6px at this owner's
// padding: 74px (55.5 BP) remains. Its 100px (75 BP) atom must overflow alone;
// first-fit must reconsider the carried atom before adding the trailing word.
func TestNestedAutoFirstFitOverfullAtomicProof(t *testing.T) {
	d, _, _ := build(t, nestedAutoFixture)
	cfg, guard := guardedRealProofConfig(t)
	r := runDocument(t, d, 100, paragraph.FirstFit, cfg)
	proof, _ := retainedAutoProof(t, r, guard)
	for _, entry := range r.Groups() {
		g, _ := r.Group(entry.GroupID)
		if g.Input.Text != "Before \uFFFC after." {
			continue
		}
		// Each break consumes its trailing space, which produces no retained ink.
		want := []khipu.ByteRange{{End: 7}, {Start: 7, End: 11}, {Start: 11, End: 17}}
		lines := g.Paragraph.VList.Lines()
		if len(lines) != len(want) || r.Geometry()[entry.OwnerID].Content.W != 74 {
			t.Fatal("wrong line partition or CSS measure", lines)
		}
		for i, line := range lines {
			if line.Horizontal.Source != want[i] || line.Horizontal.TargetWidth != 111*dimen.BP/2 {
				t.Fatal("source/target", i, line)
			}
			if (line.Horizontal.Fit == khipu.FitOverfull) != (i == 1) {
				t.Fatal("avoidable text overflow or hidden atomic overflow", i, line)
			}
		}
		middle := lines[1].Horizontal
		if middle.Width != 75*dimen.BP || middle.Residual != -39*dimen.BP/2 || middle.KnotCount != 1 {
			t.Fatal("atomic line must retain exactly 26px of overflow", middle)
		}
		placements := g.Paragraph.VList.AtomicPlacements()
		if len(placements) != 1 || placements[0].Line != 1 || placements[0].X != 0 {
			t.Fatal("lost atomic placement", placements)
		}
		if len(g.Input.AtomicSources) != 1 || r.Geometry()[g.Input.AtomicSources[0].BoxID].Frame.W != 100 {
			t.Fatal("atomic CSS width was shrunk")
		}
		var before, after int
		for _, glyph := range proof.Glyphs {
			if glyph.GroupID != entry.GroupID {
				continue
			}
			if glyph.SourceByte < 6 && glyph.Line == 0 {
				before++
			} else if glyph.SourceByte >= 11 && glyph.SourceByte < 17 && glyph.Line == 2 {
				after++
			} else {
				t.Fatal("proof attached text to the overfull atomic line", glyph)
			}
		}
		if before != 6 || after != 6 {
			t.Fatal("lost text in retained proof", before, after)
		}
		return
	}
	t.Fatal("missing overfull fixture paragraph")
}
