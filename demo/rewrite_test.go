package demo

import (
	"bytes"
	"context"
	"errors"
	"image/color"
	"reflect"
	"testing"

	"github.com/npillmayer/docrender/print"
	"github.com/npillmayer/typography/fontresource"
)

func TestPDFTransformRolesOwnershipAndOrder(t *testing.T) {
	if pdfTransform(PDFOptions{}) != nil {
		t.Fatal("default options enabled rewriting")
	}
	var original []print.Op
	for _, role := range []print.PaintRole{
		print.RolePageBackground, print.RoleFrameBackground, print.RoleBoxBackground,
		print.RoleBorder, print.RoleUnknown, print.RoleText, print.RoleMarker,
	} {
		op, err := print.NewFillRect(print.Rect{X: -2, W: 10, H: 0}, color.NRGBA{}, role)
		if err != nil {
			t.Fatal(err)
		}
		original = append(original, op)
	}
	resource, err := fontresource.Read(bytes.NewReader([]byte("retained unparsed font")), fontresource.Origin{})
	if err != nil {
		t.Fatal(err)
	}
	font, err := print.NewFontRef(resource, 12, .012)
	if err != nil {
		t.Fatal(err)
	}
	for _, glyphs := range [][]print.Glyph{
		{{ID: 9, X: 20, Y: 40}, {ID: 7, X: 10, Y: 40}, {ID: 8, X: 10, Y: 40}},
		nil, {{ID: 4, X: 30, Y: 45}},
	} {
		op, err := print.NewGlyphRun(font, glyphs, color.NRGBA{B: 80, A: 127})
		if err != nil {
			t.Fatal(err)
		}
		original = append(original, op)
	}
	source, err := print.CapturePage(t.Context(), 100, 200, func(target print.Target) error {
		batch, err := print.NewBatch(original...)
		if err != nil {
			return err
		}
		return target.Submit(batch)
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name              string
		suppress, recolor bool
		indexes           []int
	}{
		{"suppress", true, false, []int{3, 4, 5, 6, 7, 8, 9}},
		{"recolor", false, true, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}},
		{"both", true, true, []int{3, 4, 5, 6, 7, 8, 9}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ink := color.NRGBA{R: 12, G: 34, B: 56, A: 255}
			wantedInk := ink
			opts := PDFOptions{SuppressBackgrounds: tc.suppress}
			if tc.recolor {
				opts.TextColor = &ink
			}
			transform := pdfTransform(opts)
			ink = color.NRGBA{} // The policy must already own its color value.
			result, err := print.Rewrite(t.Context(), source, transform)
			if err != nil {
				t.Fatal(err)
			}
			var got []print.Op
			if err := result.Walk(func(op print.Op) error { got = append(got, op); return nil }); err != nil {
				t.Fatal(err)
			}
			var want []print.Op
			for _, index := range tc.indexes {
				op := original[index]
				if tc.recolor && index >= 6 {
					op, err = op.WithColor(wantedInk)
					if err != nil {
						t.Fatal(err)
					}
				}
				want = append(want, op)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatal("policy changed roles, no-ink material, glyph order, geometry or font")
			}
			var retained []print.Op
			if err := source.Walk(func(op print.Op) error { retained = append(retained, op); return nil }); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(retained, original) {
				t.Fatal("policy changed captured source")
			}
			if w, h := result.Size(); w != 100 || h != 200 {
				t.Fatal("policy changed page dimensions")
			}
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			failed, err := print.Rewrite(ctx, source, transform)
			if failed.Valid() || !errors.Is(err, context.Canceled) {
				t.Fatal("policy bypassed rewrite cancellation", err)
			}
		})
	}
}
