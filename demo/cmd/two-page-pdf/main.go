// two-page-pdf runs tytui's pagelayout-to-PDF experiment, with an embedded
// two-page example by default and optional HTML/template file inputs.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"

	"tytui/demo"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "two-page-pdf:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("two-page-pdf", flag.ContinueOnError)
	flags.SetOutput(stderr)
	output := flags.String("o", "output/pdf/two-page-demo.pdf", "output PDF path")
	font := flags.String("font", "../opentype/testdata/fonts/GentiumPlus-R.ttf", "explicit local static TrueType font")
	fonts := flags.String("fonts", "", "tycli YAML font mapping file (alternative to -font)")
	html := flags.String("html", "", "HTML content file (default: embedded example)")
	pageTemplate := flags.String("template", "", "HTML page-template collection file (default: embedded example)")
	css := flags.String("css", "", "additional content CSS file (after embedded styles)")
	templateCSS := flags.String("template-css", "", "additional page-template CSS file (after embedded styles)")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 || *output == "" {
		return fmt.Errorf("use -html, -css, -template, -template-css, -font or -fonts, and -o paths; no positional arguments")
	}
	var fontSet, fontsSet bool
	flags.Visit(func(f *flag.Flag) {
		fontSet = fontSet || f.Name == "font"
		fontsSet = fontsSet || f.Name == "fonts"
	})
	if fontSet && fontsSet {
		return fmt.Errorf("-font and -fonts are mutually exclusive")
	}
	fontFile := *font
	if fontsSet {
		if *fonts == "" {
			return fmt.Errorf("-fonts requires a mapping file")
		}
		fontFile = ""
	}
	data, summary, err := demo.RenderPDF(ctx, demo.PDFOptions{
		FontFile: fontFile, FontsFile: *fonts, HTMLFile: *html, TemplateFile: *pageTemplate,
		CSSFile: *css, TemplateCSSFile: *templateCSS,
	})
	if err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = writeOutput(*output, data); err != nil {
		return err
	}
	pages := "pages"
	if summary.Pages == 1 {
		pages = "page"
	}
	_, err = fmt.Fprintf(stdout, "Wrote %s: %d %s, %d glyphs, %d atomic boxes, %d continued box fragments.\n",
		*output, summary.Pages, pages, summary.Glyphs, summary.AtomicBoxes, summary.ContinuedFragments)
	return err
}

// Publish only a complete PDF, preserving an existing destination on failure.
func writeOutput(destination string, data []byte) error {
	dir := filepath.Dir(destination)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".two-page-*.pdf")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(0644); err == nil {
		_, err = f.Write(data)
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), destination)
}
