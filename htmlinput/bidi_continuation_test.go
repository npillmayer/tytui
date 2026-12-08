package htmlinput

import (
	"github.com/npillmayer/uax/bidi"
	"slices"
	"strings"
	"testing"
)

func TestBidiMarkupContinuesAtScopeBoundaries(t *testing.T) {
	for _, text := range []string{" -\n\n -", " -\r\n\r\n -", " -\u2029\u2029 -"} {
		e := Extraction{Text: text, Isolates: []Isolate{{Start: 0, End: uint64(len(text)), Direction: bidi.RightToLeft}}}
		m, err := e.BidiMarkup()
		if err != nil {
			t.Fatal(err)
		}
		e.Isolates = nil
		a, err := bidi.Analyze(strings.NewReader(text), m)
		if err != nil {
			t.Fatal(err)
		}
		want := []bidi.Segment{{Dir: bidi.RightToLeft, From: 0, To: 2}, {Dir: bidi.RightToLeft, From: uint64(len(text) - 2), To: uint64(len(text))}}
		if !slices.Equal(slices.Collect(a.LogicalSegments()), want) {
			t.Fatal("scope continuation", slices.Collect(a.LogicalSegments()))
		}
	}
	e := Extraction{Text: "ab\ncd\nef", Isolates: []Isolate{{Start: 0, End: 8, Direction: bidi.RightToLeft}, {Start: 1, End: 7, Direction: bidi.LeftToRight}}}
	if _, err := e.BidiMarkup(); err == nil || !strings.Contains(err.Error(), "coincident") {
		t.Fatal("nested continuation silently weakened", err)
	}
}
