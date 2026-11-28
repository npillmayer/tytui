// two-page-pdf runs tytui's complete pagelayout-to-PDF experiment.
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
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 || *output == "" {
		return fmt.Errorf("use -o PATH and -font PATH; no positional arguments")
	}
	data, summary, err := demo.TwoPagePDF(ctx, *font)
	if err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = writeOutput(*output, data); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "Wrote %s: %d pages, %d glyphs, %d atomic boxes, %d continued box fragments.\n",
		*output, summary.Pages, summary.Glyphs, summary.AtomicBoxes, summary.ContinuedFragments)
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
