package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"tytui/demo"
)

func main() {
	markdown := flag.String("markdown", "demo/testdata/tables/table.md", "local GFM source")
	css := flag.String("css", "demo/testdata/tables/table.css", "local table stylesheet")
	fonts := flag.String("fonts", "demo/testdata/tables/fonts.yaml", "explicit font mapping")
	width := flag.Float64("width", 460, "containing width in CSS pixels")
	out := flag.String("out", "table.svg", "SVG destination")
	flag.Parse()
	proof, err := demo.RenderTableSVG(context.Background(), *markdown, *css, *fonts, float32(*width))
	if err == nil {
		err = os.WriteFile(*out, proof.SVG, 0644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("%s: %d cell groups, %d glyphs, %d images\n", *out, len(proof.Result.Groups()), len(proof.Outline.Glyphs), len(proof.Outline.Leaves))
}
