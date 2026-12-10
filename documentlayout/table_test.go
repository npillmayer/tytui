package documentlayout_test

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"

	box "github.com/npillmayer/css-box-layout/layout"
	"github.com/npillmayer/khipu"
	"github.com/npillmayer/khipu/contracts"
	"github.com/npillmayer/typography/glyphing/paragraph"

	"tytui/documentlayout"
)

const tableSheet = `<style>table{border-collapse:separate;border-spacing:3px 4px;table-layout:auto;empty-cells:show}th,td{vertical-align:top;padding:2px;border:1px solid navy}th{background:#ddeeff}</style>`

func TestDocumentTableCellAlignment(t *testing.T) {
	source := tableSheet + `<table id="root" style="font-size:20px"><thead><tr><th>abcdefgh</th><th>abcdefgh</th><th>abcdefgh</th></tr></thead><tbody><tr><td style="text-align:left">x</td><td style="text-align:center">x</td><td style="text-align:right">x</td></tr><tr><td></td><td></td><td></td></tr></tbody></table>`
	d, _, _ := build(t, source)
	if d.Root().Box != box.BoxTable || len(d.Groups()) != 9 {
		t.Fatal("table normalization", d.Groups())
	}
	for _, breaker := range []paragraph.Breaker{paragraph.FirstFit, paragraph.KnuthPlass} {
		r := runDocument(t, d, 400, breaker, layoutConfig(t))
		geom := r.Geometry()
		for i, group := range d.Groups() {
			g, ok := r.Group(group.GroupID)
			if !ok || g.Input.OwnerID != group.OwnerID {
				t.Fatal("cell ownership", g)
			}
			if i >= 6 {
				if len(g.Paragraph.VList.Lines()) != 0 {
					t.Fatal("invented empty-cell line")
				}
				continue
			}
			if i >= 3 {
				line := g.Paragraph.VList.Lines()[0]
				want := .75 * (float64(geom[group.OwnerID].Content.W) - 10) * float64(i-3) / 2
				if math.Abs(line.Horizontal.LeftSkip.Points()-want) > 1.0/65536 {
					t.Fatalf("%s cell %d: left skip %g, want %g", breaker, i, line.Horizontal.LeftSkip.Points(), want)
				}
			}
		}
		p, err := documentlayout.BuildProof(r, cells())
		if err != nil || len(p.Decorations) != 39 {
			t.Fatal("separate cell decoration", len(p.Decorations), err)
		}
		checkSource(t, d, extractAll(t, d))
	}
}

func TestDocumentTableRejections(t *testing.T) {
	valid := `<table id="root"><thead><tr><th>A</th></tr></thead><tbody><tr><td>B</td></tr></tbody></table>`
	for _, tc := range []struct {
		name, source string
		cause        error
	}{
		{"colspan", strings.Replace(valid, "<td>", `<td colspan="2">`, 1), khipu.ErrUnsupportedPolicy},
		{"legacy-alignment", strings.Replace(valid, "<td>", `<td align="right">`, 1), khipu.ErrUnsupportedPolicy},
		{"atomic-ancestor", `<div style="display:inline-block">` + valid + `</div>`, khipu.ErrUnsupportedPolicy},
		{"positioned-ancestor", `<div style="position:fixed">` + valid + `</div>`, khipu.ErrUnsupportedPolicy},
		{"rowspan", strings.Replace(valid, "<td>", `<td rowspan="0">`, 1), khipu.ErrUnsupportedPolicy},
		{"collapse", strings.Replace(valid, `id="root"`, `id="root" style="border-collapse:collapse"`, 1), khipu.ErrUnsupportedPolicy},
		{"fixed", strings.Replace(valid, `id="root"`, `id="root" style="table-layout:fixed"`, 1), khipu.ErrUnsupportedPolicy},
		{"hide-empty", strings.Replace(valid, `id="root"`, `id="root" style="empty-cells:hide"`, 1), khipu.ErrUnsupportedPolicy},
		{"middle", strings.Replace(valid, "<td>", `<td style="vertical-align:middle">`, 1), khipu.ErrUnsupportedPolicy},
		{"length-alignment", strings.Replace(valid, "<td>", `<td style="vertical-align:top;vertical-align:2px">`, 1), khipu.ErrUnsupportedPolicy},
		{"justify", strings.Replace(valid, "<td>", `<td style="text-align:justify">`, 1), khipu.ErrUnsupportedPolicy},
		{"rtl", strings.Replace(valid, `id="root"`, `id="root" dir="rtl"`, 1), khipu.ErrUnsupportedPolicy},
		{"row-paint", strings.Replace(valid, "<thead>", `<thead style="background:red">`, 1), khipu.ErrUnsupportedPolicy},
		{"fixed-width", strings.Replace(valid, `id="root"`, `id="root" style="width:100px"`, 1), box.ErrUnsupportedTable},
		{"block-cell", strings.Replace(valid, "<td>B", "<td><p>B</p>", 1), box.ErrUnsupportedTable},
		{"unequal-row", strings.Replace(valid, "<td>B</td>", "<td>B</td><td>C</td>", 1), box.ErrInvalidTable},
		{"missing-header", `<table id="root"><tbody><tr><td>A</td></tr></tbody></table>`, box.ErrInvalidTable},
		{"caption", strings.Replace(valid, "<thead>", "<caption>C</caption><thead>", 1), khipu.ErrUnsupportedPolicy},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input, id := parse(t, tableSheet+tc.source)
			d, err := documentlayout.Build(input, id)
			if d != nil || !errors.Is(err, tc.cause) {
				t.Fatal(d, err)
			}
			if tc.cause == khipu.ErrUnsupportedPolicy && !strings.Contains(err.Error(), "/") {
				t.Fatal("lost source locator", err)
			}
			var located *box.BuildError
			if errors.As(err, &located) && (!located.HasNode || located.NodeID == 0) {
				t.Fatal("lost core source identity", err)
			}
		})
	}
}

func TestDocumentTableFailureKeepsPriorOutput(t *testing.T) {
	d, _, _ := build(t, tableSheet+`<table id="root"><thead><tr><th>A</th></tr></thead><tbody><tr><td>B B B</td></tr></tbody></table>`)
	config := layoutConfig(t)
	first := runDocument(t, d, 100, paragraph.FirstFit, config)
	geometry := first.Geometry()
	var before bytes.Buffer
	if err := documentlayout.WriteSVG(&before, first, cells()); err != nil {
		t.Fatal(err)
	}
	boom := fmt.Errorf("second cell preparation failed")
	newShaper := config.NewShaper
	calls := 0
	config.NewShaper = func() (contracts.StreamingShaper, error) {
		calls++
		if calls == 2 {
			return nil, boom
		}
		return newShaper()
	}
	failed, err := d.Layout(documentlayout.LayoutRequest{Width: 50, Breaker: paragraph.FirstFit}, config)
	if failed != nil || !errors.Is(err, boom) {
		t.Fatal(failed, err)
	}
	var after bytes.Buffer
	if err := documentlayout.WriteSVG(&after, first, cells()); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first.Geometry(), geometry) || !bytes.Equal(before.Bytes(), after.Bytes()) {
		t.Fatal("failed cell changed retained result")
	}
}
