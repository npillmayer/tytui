package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/npillmayer/docrender/print"
)

func TestRunnerPreservesPDFOnTargetRejection(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "output", "proof.pdf")
	font := "../../../../opentype/testdata/fonts/GentiumPlus-R.ttf"
	var stdout, stderr bytes.Buffer
	if err := run(context.Background(), []string{"-font", font, "-o", output}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ flag, css string }{
		{"-css", "p {color:rgba(0,0,0,0.5)!important}"},
		{"-template-css", ".page {background-color:rgba(0,0,0,0.5)}"},
	} {
		path := filepath.Join(dir, "rejected.css")
		if err := os.WriteFile(path, []byte(tc.css), 0600); err != nil {
			t.Fatal(err)
		}
		stdout.Reset()
		err := run(context.Background(), []string{"-font", font, "-o", output, tc.flag, path}, &stdout, &stderr)
		if !errors.Is(err, print.ErrUnsupported) || stdout.Len() != 0 {
			t.Fatalf("target rejection lost or reported success: %v, %q", err, stdout.String())
		}
		after, err := os.ReadFile(output)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatalf("target failure replaced existing PDF: %v", err)
		}
		entries, err := os.ReadDir(filepath.Dir(output))
		if err != nil || len(entries) != 1 {
			t.Fatalf("target failure leaked temporary output: %v, %v", entries, err)
		}
	}
}
