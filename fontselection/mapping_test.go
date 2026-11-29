package fontselection

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMappingValidation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fonts.yaml")
	for _, bad := range []string{
		"", "default: foo\nunknown: true", "default: foo\n---\ndefault: bar",
		"rules: []", "default: foo\ndefault: bar", "default: foo\nfallbacks: ['']",
		"default: foo\nrules:\n  - path: a\n    extra: true",
		"default: foo\nrules:\n  - path: a\n    path: b",
	} {
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if request, err := LoadMapping(path); err == nil || request != nil || !strings.Contains(err.Error(), path) {
			t.Fatalf("invalid mapping %q: %+v, %v", bad, request, err)
		}
	}
	if err := os.WriteFile(path, []byte("default: fonts/regular.ttf\nrules:\n  - family: serif\n    weight: 700\n    path: fonts/bold.ttf\nfallbacks: [fonts/hebrew.ttf]\n"), 0600); err != nil {
		t.Fatal(err)
	}
	r, err := LoadMapping(path)
	if err != nil {
		t.Fatal(err)
	}
	if r.DefaultPath != filepath.Join(dir, "fonts/regular.ttf") || r.Rules[0].Weight != 700 || r.Fallbacks[0] != filepath.Join(dir, "fonts/hebrew.ttf") {
		t.Fatal(r)
	}
}

func TestMappingPathsOrderAndReadFailure(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fonts.yaml")
	if request, err := LoadMapping(path); request != nil || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing mapping: %+v, %v", request, err)
	}
	absolute := filepath.Join(dir, "absolute.ttf")
	input := "default: regular.ttf\nfallbacks: [one.ttf, two.ttf]\nrules:\n" +
		"  - family: serif\n    weight: 700\n    slant: normal\n    path: bold.ttf\n" +
		"  - slant: italic\n    path: " + absolute + "\n"
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	request, err := LoadMapping(path)
	if err != nil {
		t.Fatal(err)
	}
	// Font files deliberately do not exist: loading belongs to Prepare.
	if len(request.Rules) != 2 || request.Rules[0].Family != "serif" ||
		request.Rules[0].Weight != 700 || request.Rules[0].Slant != "normal" ||
		request.Rules[0].Path != filepath.Join(dir, "bold.ttf") ||
		request.Rules[1].Path != absolute || request.Rules[1].Slant != "italic" ||
		request.Fallbacks[0] != filepath.Join(dir, "one.ttf") || request.Fallbacks[1] != filepath.Join(dir, "two.ttf") {
		t.Fatalf("mapping order/paths changed: %+v", request)
	}
}
