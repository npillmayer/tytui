package documentlayout

import (
	"fmt"
	"image/color"
	"strings"

	box "github.com/npillmayer/css-box-layout/layout"
	"github.com/npillmayer/khipu"
	"github.com/npillmayer/khipu/dimen"
	"github.com/npillmayer/typography/glyphing/paragraph"
	domstyle "github.com/npillmayer/w3c-dom/style"
	domdisplay "github.com/npillmayer/w3c-dom/style/display"
	"golang.org/x/net/html"

	"tytui/htmlinput"
)

type tablePaint struct {
	background color.NRGBA
	borders    [4]color.NRGBA
	widths     [4]float32
}

func validateTableElement(n htmlinput.Node, d box.Display, spelling string) error {
	role, tableTag := map[string]box.TableRole{"table": box.TableRoleNone, "thead": box.TableRoleHeaderGroup,
		"tbody": box.TableRoleBodyGroup, "tr": box.TableRoleRow, "th": box.TableRoleCell, "td": box.TableRoleCell}[n.Name]
	tableDisplay := d.Inner == box.InnerTable || d.Kind == box.DisplayInternal
	if tableTag != tableDisplay || tableTag && (n.Name == "table" && d.Inner != box.InnerTable || n.Name != "table" && d.Internal != role) {
		return unsupported(n.Path + ": display " + spelling + "; table elements require their supported table role")
	}
	if tableTag {
		for _, a := range n.Attributes {
			switch a.Key {
			case "align", "valign", "border", "cellpadding", "cellspacing", "width", "height":
				return unsupported(n.Path + ": use explicit CSS instead of table attribute " + a.Key)
			}
		}
	}
	if role == box.TableRoleCell {
		for _, a := range n.Attributes {
			if (a.Key == "colspan" || a.Key == "rowspan") && strings.TrimSpace(a.Val) != "1" {
				return unsupported(n.Path + ": only absent or explicit unit " + a.Key + " is supported")
			}
		}
	}
	return nil
}

func validateTableAncestors(d *htmlinput.Document, id int) error {
	for parent := d.Nodes[id].Parent; parent >= 0; parent = d.Nodes[parent].Parent {
		if d.Nodes[parent].Type != html.ElementNode {
			continue
		}
		v, err := d.Display(parent)
		if err != nil {
			return err
		}
		position, err := d.Property(parent, "position")
		if err != nil {
			return err
		}
		if v.Inner() == domdisplay.Table || v.Outer() == domdisplay.Inline && v.Inner() == domdisplay.FlowRoot || position != "static" {
			return unsupported(d.Nodes[id].Path + ": table inside a table, positioned or inline-atomic source ancestor")
		}
	}
	return nil
}

// The experiment keeps its existing resolved-pixel box profile. Table defaults
// and keyword/spacing grammar come from the DOM; unsupported modes fail here.
func tableStyle(d *htmlinput.Document, id int, display box.Display, computed *box.ComputedStyle) (tablePaint, string, error) {
	var paint tablePaint
	fail := func(key string, err error) (tablePaint, string, error) {
		return tablePaint{}, "", fmt.Errorf("%s: %w: %w", d.Nodes[id].Path, unsupported(key), err)
	}
	keyword := func(key string) (string, error) {
		v, err := d.Property(id, key)
		if err != nil {
			return "", err
		}
		return domstyle.ParseBoxKeyword(key, v)
	}
	for _, policy := range []struct{ key, want string }{{"direction", "ltr"}, {"writing-mode", "horizontal-tb"}, {"box-sizing", "content-box"}, {"border-collapse", "separate"}, {"empty-cells", "show"}, {"table-layout", "auto"}} {
		v, err := keyword(policy.key)
		if err != nil {
			return fail(policy.key, err)
		}
		if v != policy.want {
			return fail(policy.key, fmt.Errorf("requires %s, got %s", policy.want, v))
		}
	}
	if display.Inner == box.InnerTable {
		if err := validateTableAncestors(d, id); err != nil {
			return fail("ancestry", err)
		}
		v, err := d.Property(id, "border-spacing")
		if err != nil {
			return fail("border-spacing", err)
		}
		spacing, err := domstyle.ParseBorderSpacing(v)
		if err != nil {
			return fail("border-spacing", err)
		}
		var values [2]box.Length
		for i, s := range spacing {
			if s.Kind != domstyle.AbsoluteLength {
				return fail("border-spacing", fmt.Errorf("requires resolved absolute lengths"))
			}
			values[i] = box.Length{Kind: box.LenPx, Value: float32(s.Absolute.CSSPixels())}
		}
		computed.Table = &box.TableStyle{BorderSpacingX: values[0], BorderSpacingY: values[1]}
	}
	alignment := ""
	if display.Internal == box.TableRoleCell {
		v, err := keyword("vertical-align")
		if err != nil {
			return fail("vertical-align", err)
		}
		if v != "top" {
			return fail("vertical-align", fmt.Errorf("requires top, got %s", v))
		}
		alignment, err = keyword("text-align")
		if err != nil {
			return fail("text-align", err)
		}
		switch alignment {
		case "start":
			alignment = "left"
		case "end":
			alignment = "right"
		case "left", "right", "center":
		default:
			return fail("text-align", fmt.Errorf("unsupported %s", alignment))
		}
	}
	var err error
	paint.background, err = d.Color(id, "background-color")
	if err != nil {
		return fail("background-color", err)
	}
	if display.Kind == box.DisplayInternal && display.Internal != box.TableRoleCell && paint.background.A != 0 {
		return fail("background-color", fmt.Errorf("row/group decoration is unsupported"))
	}
	for i, side := range []string{"top", "right", "bottom", "left"} {
		v, err := keyword("border-" + side + "-style")
		if err != nil {
			return fail("border", err)
		}
		if v != "none" && v != "hidden" && v != "solid" {
			return fail("border", fmt.Errorf("only separate solid borders are supported"))
		}
		paint.borders[i], err = d.Color(id, "border-"+side+"-color")
		if err != nil {
			return fail("border", err)
		}
	}
	paint.widths = [4]float32{computed.Border.Top.Value, computed.Border.Right.Value, computed.Border.Bottom.Value, computed.Border.Left.Value}
	return paint, alignment, nil
}

func cellHorizontal(alignment string) *paragraph.HorizontalLayout {
	h := &paragraph.HorizontalLayout{}
	if alignment == "left" || alignment == "center" {
		h.RightSkip = khipu.KnotCore{MaxW: dimen.Fil}
	}
	if alignment == "right" || alignment == "center" {
		h.LeftSkip = khipu.KnotCore{MaxW: dimen.Fil}
	}
	return h
}

func (p *Proof) tableDecorations(d *Document) {
	frames := make(map[box.BoxID]ProofRect, len(p.Boxes))
	for _, b := range p.Boxes {
		frames[b.BoxID] = b.Frame
	}
	add := func(id box.BoxID, r ProofRect, c color.NRGBA) {
		if r.W > 0 && r.H > 0 && c.A != 0 {
			p.Decorations = append(p.Decorations, ProofDecoration{id, r, c})
		}
	}
	var walk func(*box.LayoutNode)
	walk = func(n *box.LayoutNode) {
		if paint, ok := d.tablePaint[n.NodeID]; ok {
			if f, exists := frames[n.BoxID]; exists {
				add(n.BoxID, f, paint.background)
				t, r, b, l := .75*float64(paint.widths[0]), .75*float64(paint.widths[1]), .75*float64(paint.widths[2]), .75*float64(paint.widths[3])
				for i, rect := range []ProofRect{{f.X, f.Y, f.W, t}, {f.X + f.W - r, f.Y, r, f.H}, {f.X, f.Y + f.H - b, f.W, b}, {f.X, f.Y, l, f.H}} {
					add(n.BoxID, rect, paint.borders[i])
				}
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(d.root)
}
