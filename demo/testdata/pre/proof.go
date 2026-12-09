//go:build ignore

// Run from the tytui root. This explicitly generates only the pre proof controls.
package main

import (
	"context"
	"fmt"
	"os"
	"tytui/demo"
)

func main() {
	ctx := context.Background()
	font := "../opentype/testdata/fonts/GentiumPlus-R.ttf"
	base := "demo/testdata/pre/"
	if err := os.MkdirAll("output/pdf", 0755); err != nil {
		panic(err)
	}
	for _, v := range []struct {
		name  string
		width float32
	}{{"narrow", 180}, {"wide", 650}} {
		proof, err := demo.RenderPreSVG(ctx, font, base+"content.html", v.width)
		if err != nil {
			panic(err)
		}
		pdf, summary, err := demo.RenderPDF(ctx, demo.PDFOptions{FontFile: font, HTMLFile: base + "content.html", TemplateFile: base + v.name + "-template.html"})
		if err != nil {
			panic(err)
		}
		if err := os.WriteFile(base+v.name+".svg", proof.SVG, 0644); err != nil {
			panic(err)
		}
		if err := os.WriteFile("output/pdf/pre-"+v.name+".pdf", pdf, 0644); err != nil {
			panic(err)
		}
		fmt.Printf("%s: %d lines, allocation %.6fpx, text %.6fpx; PDF %+v\n", v.name, len(proof.Outline.Lines), proof.Allocation.W, proof.TextBounds.W, summary)
	}
}
