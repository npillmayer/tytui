package htmlinput

import (
	"fmt"
	"image/color"

	domcss "github.com/npillmayer/w3c-dom/style/css"
)

// Color resolves a checked foreground/background/border color in original DOM
// ancestry, including currentcolor. The returned value is detached.
func (d *Document) Color(id int, property string) (color.NRGBA, error) {
	if d == nil || id < 0 || id >= len(d.Nodes) {
		return color.NRGBA{}, fmt.Errorf("unknown DOM node %d", id)
	}
	n := d.Nodes[id]
	c, err := domcss.GetColor(n.styled, property)
	if err != nil {
		return color.NRGBA{}, fmt.Errorf("%s: %w", n.Path, err)
	}
	return c, nil
}
