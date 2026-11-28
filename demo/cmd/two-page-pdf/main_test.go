package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
	stdout.Reset()
	if err = run(context.Background(), []string{"-font", output + ".missing", "-o", output}, &stdout, &stderr); err == nil {
		t.Fatal("missing font succeeded")
	}
	after, err := os.ReadFile(output)
	if err != nil || !bytes.Equal(before, after) || stdout.Len() != 0 {
		t.Fatalf("failure replaced existing output or reported success: %v", err)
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
	if stdout.Len() != 0 || !strings.Contains(stderr.String(), "-font") {
		t.Fatalf("help: %q, %q", stdout.String(), stderr.String())
	}
}
