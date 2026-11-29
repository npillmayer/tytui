package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/npillmayer/docrender/print"
)

func TestRunnerPreservesPDFOnCaptureOrReplayFailure(t *testing.T) {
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
	for _, tc := range []struct{ flag, name, content, phase string }{
		{"-css", "glyphs.css", "p {color:rgba(0,0,0,0.5)!important}", "replay page 1"},
		{"-template-css", "page.css", ".page {background-color:rgba(0,0,0,0.5)}", "replay page 1"},
		{"-css", "capture.css", ".story {border-top-color:#ff0000}", "capture page 1"},
		{"-html", "late.html", `<body style="hyphens:none"><p>First page.</p>` +
			`<p style="break-before:page;color:rgba(0,0,0,0.5)">Second page.</p></body>`, "replay page 2"},
	} {
		path := filepath.Join(dir, tc.name)
		if err := os.WriteFile(path, []byte(tc.content), 0600); err != nil {
			t.Fatal(err)
		}
		stdout.Reset()
		err := run(context.Background(), []string{"-font", font, "-o", output, tc.flag, path}, &stdout, &stderr)
		if !errors.Is(err, print.ErrUnsupported) || stdout.Len() != 0 || !strings.Contains(err.Error(), tc.phase) {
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
