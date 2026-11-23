package htmlinput

import (
	"errors"
	"strings"
	"testing"

	"github.com/npillmayer/khipu/dimen"
	"github.com/npillmayer/uax/bidi"
	domstyle "github.com/npillmayer/w3c-dom/style"
	"github.com/npillmayer/w3c-dom/style/textstyle"
)

func TestSharedResolverFacadeSourceContext(t *testing.T) {
	d := parseTest(t, `<html lang="he" style="font-size:20px"><body>
<div dir="auto" style="font-size:150%;color:navy;font-weight:500">
אב <p style="font-size:2em;color:currentcolor;font-weight:bolder">é &amp; a</p>
</div></body></html>`)
	id := nodeNamed(d, "p")
	styles, err := d.ResolvedStyles(id)
	if err != nil {
		t.Fatal(err)
	}
	s := styles[id]
	if s.EmSize != 45*dimen.BP || s.Language != "he" || s.Direction != bidi.RightToLeft || s.Color != "navy" || s.Weight != 700 || s.UnicodeBidi != "normal" {
		t.Fatalf("shared source context/conversion: %+v", s)
	}
	e, err := d.Extract(id)
	if err != nil || e.Text != "é & a" || e.Styles[0].Style != s {
		t.Fatalf("extraction facade: %+v %v", e, err)
	}
}

func TestSharedResolverRetainsSourceError(t *testing.T) {
	d := parseTest(t, `<div style="font-size:calc(1em + 1px)"><p>text</p></div>`)
	id := nodeNamed(d, "p")
	s, err := d.ResolvedStyles(id)
	var source *textstyle.Error
	parent := d.Nodes[nodeNamed(d, "div")]
	if s != nil || !errors.As(err, &source) || !errors.Is(err, domstyle.ErrInvalidValue) || source.Node != parent.styled.HTMLNode() || source.Property != "font-size" || !strings.Contains(err.Error(), parent.Path) {
		t.Fatalf("error lost identity, cause or locator: %v %v", s, err)
	}
}

func TestInvalidDeclarationsCannotDisappearBeforeResolution(t *testing.T) {
	for _, source := range []string{
		`<p style="width:-1px;width:10px">x</p>`,
		`<style>.unmatched {width:-1px}</style><p>x</p>`,
		`<style>p {padding:-1px}</style><p>x</p>`,
	} {
		if d, err := Parse("invalid.html", strings.NewReader(source)); d != nil || !errors.Is(err, domstyle.ErrInvalidValue) {
			t.Fatalf("invalid declaration disappeared: %v %v", d, err)
		}
	}
	if d, err := ParseWithCSS("invalid.html", strings.NewReader(`<p>x</p>`), `p {width:NaNpx}`); d != nil || !errors.Is(err, domstyle.ErrInvalidValue) {
		t.Fatalf("additional CSS lost error: %v %v", d, err)
	}
}
