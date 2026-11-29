package main

import (
	"bytes"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/carlos7ags/folio/reader"
)

func TestRunnerRewriteBothExamples(t *testing.T) {
	for _, example := range []string{"embedded", "notebook"} {
		t.Run(example, func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "rewritten.pdf")
			args := []string{"-suppress-backgrounds", "-text-color", "#000000", "-o", output}
			wantInk := [3]float64{}
			if example == "embedded" {
				args = append(args, "-font", "../../../../opentype/testdata/fonts/GentiumPlus-R.ttf")
			} else {
				dir := filepath.Join("..", "..", "testdata", "notebook")
				args = append(args, "-html", filepath.Join(dir, "content.html"), "-template", filepath.Join(dir, "pages.html"),
					"-css", filepath.Join(dir, "content.css"), "-template-css", filepath.Join(dir, "pages.css"),
					"-fonts", filepath.Join(dir, "fonts.yaml"), "-text-color", "#204060")
				wantInk = [3]float64{32.0 / 255, 64.0 / 255, 96.0 / 255}
			}
			var stdout, stderr bytes.Buffer
			if err := run(t.Context(), args, &stdout, &stderr); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			doc, err := reader.ParseWithOptions(data, reader.ReadOptions{Strictness: reader.StrictnessStrict})
			if err != nil {
				t.Fatal(err)
			}
			if doc.PageCount() != 2 || !strings.Contains(stdout.String(), "2 pages") || !strings.Contains(stdout.String(), "2 atomic boxes") {
				t.Fatal("rewrite changed example selection", stdout.String())
			}
			for i := range 2 {
				page, err := doc.Page(i)
				if err != nil {
					t.Fatal(err)
				}
				stream, err := page.ContentStream()
				if err != nil {
					t.Fatal(err)
				}
				var ink [3]float64
				glyphs := 0
				for _, op := range reader.ParseContentStream(stream) {
					switch op.Operator {
					case "rg":
						for j := range ink {
							ink[j], err = strconv.ParseFloat(op.Operands[j].Value, 64)
							if err != nil {
								t.Fatal(err)
							}
						}
					case "Tj":
						for j := range ink {
							if math.Abs(ink[j]-wantInk[j]) > 1e-6 {
								t.Fatal("text-color flag not applied", ink)
							}
						}
						glyphs++
					case "re":
						if op.Operands[0].Value == "0" && op.Operands[1].Value == "0" && op.Operands[2].Value == "480" && op.Operands[3].Value == "660" {
							t.Fatal("suppress-backgrounds kept page background")
						}
					}
				}
				if glyphs == 0 {
					t.Fatal("rewrite lost glyphs")
				}
			}
		})
	}
}

func TestRunnerInvalidRewriteOptionsPreserveOutput(t *testing.T) {
	output := filepath.Join(t.TempDir(), "existing.pdf")
	before := []byte("previous output")
	if err := os.WriteFile(output, before, 0600); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"", "red", "#123", "#11223344", "112233", "#gg0000", " #123456"} {
		var stdout, stderr bytes.Buffer
		err := run(t.Context(), []string{"-font", "missing.ttf", "-text-color", value, "-o", output}, &stdout, &stderr)
		if err == nil || !strings.Contains(err.Error(), "-text-color") || stdout.Len() != 0 {
			t.Fatal("bad color was not rejected before loading inputs", value, err)
		}
		after, err := os.ReadFile(output)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("bad color replaced output", err)
		}
	}
	entries, err := os.ReadDir(filepath.Dir(output))
	if err != nil || len(entries) != 1 {
		t.Fatal("bad color left temporary output", err)
	}
	for _, tc := range []struct {
		value string
		want  color.NRGBA
	}{
		{"#000000", color.NRGBA{A: 255}},
		{"#aBcD09", color.NRGBA{R: 171, G: 205, B: 9, A: 255}},
	} {
		if got, err := parseTextColor(tc.value); err != nil || got != tc.want {
			t.Fatal("valid opaque RGB rejected", got, err)
		}
	}
	var stdout, stderr bytes.Buffer
	if err := run(t.Context(), []string{"-h"}, &stdout, &stderr); err != nil ||
		!strings.Contains(stderr.String(), "-suppress-backgrounds") || !strings.Contains(stderr.String(), "-text-color") {
		t.Fatal("rewrite flags missing from help", err)
	}
}

func TestRunnerRewriteStillPreservesOutputOnLateFailure(t *testing.T) {
	dir := t.TempDir()
	output, html := filepath.Join(dir, "existing.pdf"), filepath.Join(dir, "late.html")
	before := []byte("previous output")
	if err := os.WriteFile(output, before, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(html, []byte(`<body style="hyphens:none"><p>First page.</p><p style="break-before:page;color:rgba(0,0,0,0.5)">Second page.</p></body>`), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	err := run(t.Context(), []string{"-font", "../../../../opentype/testdata/fonts/GentiumPlus-R.ttf", "-html", html, "-suppress-backgrounds", "-o", output}, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "replay page 2") || stdout.Len() != 0 {
		t.Fatal("late replay failure lost", err)
	}
	after, err := os.ReadFile(output)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("late failure replaced output", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 2 {
		t.Fatal("late failure leaked temporary output", err)
	}
}
