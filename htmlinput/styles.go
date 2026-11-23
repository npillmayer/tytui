package htmlinput

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"github.com/npillmayer/cords/styled"
	"github.com/npillmayer/khipu/dimen"
	typestyle "github.com/npillmayer/typography/style"
	"github.com/npillmayer/uax/bidi"
	domdimen "github.com/npillmayer/w3c-dom/dimen"
	"github.com/npillmayer/w3c-dom/style/textstyle"
	"github.com/npillmayer/w3c-dom/styledtree"
)

// Isolate supplies zero-byte bidi markup; it does not change source coordinates.
type Isolate struct {
	Start, End uint64
	Direction  bidi.Direction
}

// ResolvedStyles returns detached computed typography for a selected subtree and
// its ancestors, without applying single-paragraph eligibility. Source CSS and
// HTML text semantics are resolved by w3c-dom/style/textstyle. The document must
// remain stable during this call; no font services are consulted. Line-height and
// hyphens remain application policies, outside typography/style.Style.
func (d *Document) ResolvedStyles(selected int) (map[int]typestyle.Style, error) {
	if d == nil || selected < 0 || selected >= len(d.Nodes) {
		return nil, fmt.Errorf("unknown DOM node %d", selected)
	}
	return d.resolvedStyles(selected)
}

func (d *Document) resolvedStyles(selected int) (map[int]typestyle.Style, error) {
	needed := make(map[int]bool)
	for id := selected; id >= 0; id = d.Nodes[id].Parent {
		needed[id] = true
	}
	var descendants func(int)
	descendants = func(id int) {
		needed[id] = true
		for _, child := range d.Nodes[id].Children {
			descendants(child)
		}
	}
	descendants(selected)
	ids := make([]int, 0, len(needed))
	nodes := make([]*styledtree.StyNode, 0, len(needed))
	for _, n := range d.Nodes {
		if needed[n.ID] {
			ids = append(ids, n.ID)
			nodes = append(nodes, n.styled)
		}
	}
	snapshots, err := textstyle.Resolve(nodes...)
	if err != nil {
		var source *textstyle.Error
		if errors.As(err, &source) {
			for _, n := range d.Nodes {
				if n.styled.HTMLNode() == source.Node {
					return nil, fmt.Errorf("%s: %w", n.Path, err)
				}
			}
		}
		return nil, err
	}
	result := make(map[int]typestyle.Style, len(ids))
	for i, s := range snapshots {
		mapped, err := typographyStyle(s)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", d.Nodes[ids[i]].Path, err)
		}
		result[ids[i]] = mapped
	}
	return result, nil
}

func typographyStyle(s textstyle.Style) (typestyle.Style, error) {
	// Keep the conversion explicit even though these libraries currently share
	// 65536 DU per big point. In particular, khipu's PX/PT constants differ.
	size := math.Round(float64(s.FontSize) * float64(dimen.BP) / float64(domdimen.BP))
	if math.IsNaN(size) || math.IsInf(size, 0) || size < 1 || size >= float64(dimen.Fil) {
		return typestyle.Style{}, fmt.Errorf("computed font-size is outside typography's finite range")
	}
	direction := bidi.LeftToRight
	if s.Direction == textstyle.RightToLeft {
		direction = bidi.RightToLeft
	}
	return typestyle.Style{
		Family: s.Family, EmSize: dimen.DU(size), Weight: s.Weight,
		Slant: s.Slant, Color: s.Color, Language: s.Language,
		Direction: direction, WhiteSpace: s.WhiteSpace, UnicodeBidi: s.UnicodeBidi,
	}, nil
}

// StyledText constructs a persistent text with explicitly assigned style ranges.
// It deliberately avoids the current cords TextBuilder's style-loss path.
func (e *Extraction) StyledText() (styled.Text, error) {
	if err := e.Validate(e.Text); err != nil {
		return styled.Text{}, err
	}
	text := styled.TextFromString(e.Text)
	for _, span := range e.Styles {
		var err error
		text, err = text.Style(span.Style, span.Start, span.End)
		if err != nil {
			return styled.Text{}, err
		}
	}
	return text, nil
}

// BidiMarkup maps isolate boundaries to the UAX library's zero-byte delimiters.
// The callback can represent one close and one open at each byte position.
func (e *Extraction) BidiMarkup() (bidi.OutOfLineBidiMarkup, error) {
	ordered := append([]Isolate(nil), e.Isolates...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Start < ordered[j].Start })
	var stack []uint64
	for _, span := range ordered {
		for len(stack) > 0 && span.Start >= stack[len(stack)-1] {
			stack = stack[:len(stack)-1]
		}
		if len(stack) > 0 && span.End > stack[len(stack)-1] {
			return nil, fmt.Errorf("crossing bidi isolates")
		}
		stack = append(stack, span.End)
	}
	boundaries := make(map[uint64]int)
	for _, span := range e.Isolates {
		if span.Start >= span.End || span.End > uint64(len(e.Text)) {
			return nil, fmt.Errorf("invalid bidi isolate range")
		}
		open := bidi.MarkupLRI
		if span.Direction == bidi.RightToLeft {
			open = bidi.MarkupRLI
		} else if span.Direction != bidi.LeftToRight {
			return nil, fmt.Errorf("invalid isolate direction")
		}
		if boundaries[span.Start]&^bidi.MarkupPDI != 0 || boundaries[span.End]&bidi.MarkupPDI != 0 {
			return nil, fmt.Errorf("coincident nested bidi boundaries are unsupported")
		}
		boundaries[span.Start] |= open
		boundaries[span.End] |= bidi.MarkupPDI
	}
	return func(pos uint64) int { return boundaries[pos] }, nil
}
