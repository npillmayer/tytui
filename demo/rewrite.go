package demo

import (
	"image/color"

	"github.com/npillmayer/docrender/print"
)

// pdfTransform snapshots the optional demo paint policy. The print package owns
// traversal, immutable publication and failure handling; this callback only
// selects which operations to keep and which paint to replace.
func pdfTransform(opts PDFOptions) print.Transform {
	suppress := opts.SuppressBackgrounds
	recolor := opts.TextColor != nil
	if !suppress && !recolor {
		return nil
	}
	var ink color.NRGBA
	if recolor {
		ink = *opts.TextColor
	}
	return func(op print.Op, emit print.Emit) error {
		if suppress && op.Kind() == print.OpFillRect {
			switch op.Role() {
			case print.RolePageBackground, print.RoleFrameBackground, print.RoleBoxBackground:
				return nil
			}
		}
		if recolor && (op.Kind() == print.OpGlyphRun || op.Role() == print.RoleMarker) {
			replacement, err := op.WithColor(ink)
			if err != nil {
				return err
			}
			return emit(replacement)
		}
		return emit(op)
	}
}
