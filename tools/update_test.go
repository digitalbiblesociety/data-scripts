package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseScalar(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "double quoted escapes", raw: `"first\nsecond"`, want: "first\nsecond"},
		{name: "single quoted apostrophe", raw: `'writer''s'`, want: "writer's"},
		{name: "bare comment", raw: "value # explanation", want: "value"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseScalar(tt.raw)
			if err != nil {
				t.Fatalf("parseScalar(%q): %v", tt.raw, err)
			}
			if got != tt.want {
				t.Fatalf("parseScalar(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}

	if _, err := parseScalar("|"); err == nil {
		t.Fatal("parseScalar accepted an unsupported multiline scalar")
	}
}

func TestValidateFileChecksNestedFonts(t *testing.T) {
	path := writeFixture(t, `---
script: Test
name: Test
requires_font: false
unicode: false
screen_fonts:
  - name: System Font
    provider: System
---
`)

	errs := validateFile(path)
	if !containsError(errs, `screen_fonts item 1: missing required key "url"`) {
		t.Fatalf("validateFile errors = %q; missing nested URL error", errs)
	}
}

func TestRunExportRejectsInvalidBooleanBeforeWriting(t *testing.T) {
	root := chdirTemp(t)
	writeCorpusFile(t, root, `---
script: Test
name: Test
requires_font: false
unicode: ture
---
`)
	const sentinel = "existing output\n"
	if err := os.WriteFile("scripts.json", []byte(sentinel), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := runExport("scripts", false); code == 0 {
		t.Fatal("runExport accepted an invalid boolean")
	}
	got, err := os.ReadFile("scripts.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != sentinel {
		t.Fatalf("runExport changed output after validation failure: %q", got)
	}
}

func TestRunExportEmitsCorpusRecord(t *testing.T) {
	root := chdirTemp(t)
	writeCorpusFile(t, root, `---
script: Test
name: Test
requires_font: false
unicode: false
screen_fonts:
  - name: Test Font
    url: "https://example.com/font"
    provider: Example
    notes: "A quoted note"
---

Description text.
`)
	if code := runExport("scripts", false); code != 0 {
		t.Fatalf("runExport exit %d", code)
	}
	raw, err := os.ReadFile("scripts.json")
	if err != nil {
		t.Fatal(err)
	}
	var records []exportEntry
	if err := json.Unmarshal(raw, &records); err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Description != "Description text." {
		t.Fatalf("unexpected records: %#v", records)
	}
	if got := records[0].ScreenFonts[0].URL; got != "https://example.com/font" {
		t.Fatalf("screen font URL = %q", got)
	}
}

// chdirTemp moves into a fresh directory because runExport writes to fixed
// relative paths.
func chdirTemp(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	prev, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(prev) })
	return root
}

func writeCorpusFile(t *testing.T, root, data string) {
	t.Helper()
	dir := filepath.Join(root, "scripts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Test.md"), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeFixture(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Test.md")
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func containsError(errs []string, want string) bool {
	for _, err := range errs {
		if strings.Contains(err, want) {
			return true
		}
	}
	return false
}
