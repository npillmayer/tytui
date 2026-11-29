package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlos7ags/folio/core"
	"github.com/carlos7ags/folio/reader"
)

func TestNotebookFileExample(t *testing.T) {
	example := filepath.Join("..", "..", "testdata", "notebook")
	output := filepath.Join(t.TempDir(), "notebook.pdf")
	var stdout, stderr bytes.Buffer
	err := run(context.Background(), []string{
		"-html", filepath.Join(example, "content.html"),
		"-template", filepath.Join(example, "pages.html"),
		"-css", filepath.Join(example, "content.css"),
		"-template-css", filepath.Join(example, "pages.css"),
		"-fonts", filepath.Join(example, "fonts.yaml"),
		"-o", output,
	}, &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	document, err := reader.ParseWithOptions(data, reader.ReadOptions{Strictness: reader.StrictnessStrict})
	if err != nil {
		t.Fatal(err)
	}
	if document.PageCount() != 2 || !strings.Contains(stdout.String(), "2 atomic boxes") ||
		!strings.Contains(stdout.String(), "4 continued box fragments") {
		t.Fatalf("example coverage: %d pages, %q", document.PageCount(), stdout.String())
	}
	for i, wantFonts := range []int{1, 2} {
		page, err := document.Page(i)
		if err != nil {
			t.Fatal(err)
		}
		if page.Width != 480 || page.Height != 660 {
			t.Fatalf("page %d: %g x %g bp", i+1, page.Width, page.Height)
		}
		resources, err := page.Resources()
		if err != nil {
			t.Fatal(err)
		}
		obj, err := document.ResolveObject(resources.Get("Font"))
		if err != nil {
			t.Fatal(err)
		}
		fonts, ok := obj.(*core.PdfDictionary)
		if !ok || fonts.Len() != wantFonts {
			t.Fatalf("page %d did not use the expected mapped fonts: %v", i+1, obj)
		}
		stream, err := page.ContentStream()
		if err != nil {
			t.Fatal(err)
		}
		glyphs := 0
		for _, op := range reader.ParseContentStream(stream) {
			if op.Operator == "Tj" {
				code := op.Operands[0].Value
				if len(code) != 2 || code[0] == 0 && code[1] == 0 {
					t.Fatalf("page %d contains a missing glyph: %x", i+1, code)
				}
				glyphs++
			}
		}
		if glyphs == 0 {
			t.Fatalf("page %d has no glyph output", i+1)
		}
	}
}

func TestRunnerPublishesCompletePDFAndPreservesItOnFailure(t *testing.T) {
	output := filepath.Join(t.TempDir(), "nested", "proof.pdf")
	var stdout, stderr bytes.Buffer
	err := run(context.Background(), []string{
		"-font", "../../../../opentype/testdata/fonts/GentiumPlus-R.ttf",
		"-o", output,
	}, &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(before, []byte("%PDF-")) || !bytes.HasSuffix(bytes.TrimSpace(before), []byte("%%EOF")) ||
		!strings.Contains(stdout.String(), "2 pages") {
		t.Fatalf("incomplete output: %d bytes, stdout %q", len(before), stdout.String())
	}
	badTemplate := filepath.Join(t.TempDir(), "bad-template.html")
	badHTML := filepath.Join(t.TempDir(), "bad-content.html")
	badCSS := filepath.Join(t.TempDir(), "bad.css")
	unsupportedCSS := filepath.Join(t.TempDir(), "unsupported.css")
	for path, text := range map[string]string{
		badTemplate:    "<html><body>No page-template definitions.</body></html>",
		badHTML:        "<html><body style='transform:none'><p>Unsupported CSS.</p></body></html>",
		badCSS:         "p {color:red;broken}",
		unsupportedCSS: "p {transform:none}",
	} {
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct{ flag, path string }{
		{"-font", output + ".missing"},
		{"-html", output + ".missing"},
		{"-template", output + ".missing"},
		{"-css", output + ".missing"},
		{"-template-css", output + ".missing"},
		{"-html", badHTML},
		{"-template", badTemplate},
		{"-css", badCSS},
		{"-template-css", badCSS},
		{"-css", unsupportedCSS},
		{"-template-css", unsupportedCSS},
	} {
		stdout.Reset()
		args := []string{"-font", "../../../../opentype/testdata/fonts/GentiumPlus-R.ttf", "-o", output, tc.flag, tc.path}
		if err = run(context.Background(), args, &stdout, &stderr); err == nil || !strings.Contains(err.Error(), tc.path) {
			t.Fatalf("%s input error did not identify the file: %v", tc.flag, err)
		}
		after, err := os.ReadFile(output)
		if err != nil || !bytes.Equal(before, after) || stdout.Len() != 0 {
			t.Fatalf("failure replaced existing output or reported success: %v", err)
		}
	}
	entries, err := os.ReadDir(filepath.Dir(output))
	if err != nil || len(entries) != 1 {
		t.Fatalf("temporary output leaked: %v, %v", entries, err)
	}
}

func TestRunnerHelpDoesNotLoadFonts(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run(context.Background(), []string{"-h"}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if stdout.Len() != 0 || !strings.Contains(stderr.String(), "-font") ||
		!strings.Contains(stderr.String(), "-fonts") ||
		!strings.Contains(stderr.String(), "-css") || !strings.Contains(stderr.String(), "-template-css") ||
		!strings.Contains(stderr.String(), "-html") || !strings.Contains(stderr.String(), "-template") {
		t.Fatalf("help: %q, %q", stdout.String(), stderr.String())
	}
}

func TestRunnerFontMappingAndFailures(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "mapped.pdf")
	var stdout, stderr bytes.Buffer
	if err := run(context.Background(), []string{
		"-fonts", "../../../tycli/examples/fonts.yaml", "-o", output,
	}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(before, []byte("%PDF-")) || !strings.Contains(stdout.String(), "2 pages") {
		t.Fatalf("mapped example did not complete: %q", stdout.String())
	}
	font, err := filepath.Abs("../../../../opentype/testdata/fonts/GentiumPlus-R.ttf")
	if err != nil {
		t.Fatal(err)
	}
	invalid, missingFont, badRule := filepath.Join(dir, "invalid.yaml"), filepath.Join(dir, "missing-font.yaml"), filepath.Join(dir, "bad-rule.yaml")
	for path, text := range map[string]string{
		invalid:     "default: font.ttf\nunknown: true\n",
		missingFont: "default: absent.ttf\n",
		badRule:     "default: " + font + "\nrules:\n  - weight: -1\n    path: " + font + "\n",
	} {
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{
		{"-fonts", filepath.Join(dir, "missing.yaml")},
		{"-fonts", invalid}, {"-fonts", missingFont}, {"-fonts", badRule},
		{"-fonts", ""}, {"-font", font, "-fonts", "../../../tycli/examples/fonts.yaml"},
	} {
		stdout.Reset()
		if err := run(context.Background(), append(args, "-o", output), &stdout, &stderr); err == nil {
			t.Fatalf("accepted invalid font input: %v", args)
		}
		after, err := os.ReadFile(output)
		if err != nil || !bytes.Equal(before, after) || stdout.Len() != 0 {
			t.Fatalf("font failure replaced output or reported success: %v", err)
		}
	}
}

func TestRunnerUsesCustomHTMLTemplateAndCSS(t *testing.T) {
	dir := t.TempDir()
	html, pageTemplate, output := filepath.Join(dir, "input.html"), filepath.Join(dir, "pages.html"), filepath.Join(dir, "custom.pdf")
	css, templateCSS := filepath.Join(dir, "content.css"), filepath.Join(dir, "pages.css")
	for path, text := range map[string]string{
		html: "<html><body style='hyphens:none'><p>One custom sheet.</p></body></html>",
		pageTemplate: `<html><body><template id="custom" data-type="page">
			<div id="sheet" style="width:400px;height:300px">
				<div style="position:fixed;left:20px;top:20px;width:360px;height:260px;flow-from:main"></div>
			</div></template></body></html>`,
		css:         "p {color:#ff0000}",
		templateCSS: "#sheet {width:440px!important;height:320px!important}",
	} {
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var stdout, stderr bytes.Buffer
	if err := run(context.Background(), []string{
		"-font", "../../../../opentype/testdata/fonts/GentiumPlus-R.ttf",
		"-html", html, "-template", pageTemplate, "-o", output,
		"-css", css, "-template-css", templateCSS,
	}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	document, err := reader.ParseWithOptions(data, reader.ReadOptions{Strictness: reader.StrictnessStrict})
	if err != nil {
		t.Fatal(err)
	}
	if document.PageCount() != 1 || !strings.Contains(stdout.String(), "1 page,") {
		t.Fatalf("custom content page count: %d, %q", document.PageCount(), stdout.String())
	}
	page, err := document.Page(0)
	if err != nil {
		t.Fatal(err)
	}
	if page.Width != 330 || page.Height != 240 {
		t.Fatalf("custom template dimensions: %g x %g", page.Width, page.Height)
	}
	stream, err := page.ContentStream()
	if err != nil {
		t.Fatal(err)
	}
	var rgb [3]string
	glyphs := 0
	for _, op := range reader.ParseContentStream(stream) {
		switch op.Operator {
		case "rg":
			for i := range rgb {
				rgb[i] = op.Operands[i].Value
			}
		case "Tj":
			if rgb != [3]string{"1", "0", "0"} {
				t.Fatalf("content CSS color: %v", rgb)
			}
			glyphs++
		}
	}
	if glyphs == 0 {
		t.Fatal("no glyphs to check")
	}
}
