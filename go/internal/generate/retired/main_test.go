package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderAliasesTheReplacement(t *testing.T) {
	out, err := render([]alias{{"SourceRedHat", "SourceVendor", "red-hat became vendor"}}, map[string]bool{"SourceVendor": true})
	if err != nil {
		t.Fatal(err)
	}
	want := "// Deprecated: red-hat became vendor. Use SourceVendor.\nconst SourceRedHat = SourceVendor\n"
	if !strings.Contains(string(out), want) {
		t.Fatalf("output lacks the alias:\n%s", out)
	}
}

func TestRenderRefusesARetiredNameGeneratedAgain(t *testing.T) {
	_, err := render([]alias{{"SourceRedHat", "SourceVendor", "why"}}, map[string]bool{"SourceRedHat": true, "SourceVendor": true})
	if err == nil || !strings.Contains(err.Error(), "generated again") {
		t.Fatalf("err = %v, want a refusal", err)
	}
}

func TestRenderRefusesAMissingReplacement(t *testing.T) {
	_, err := render([]alias{{"SourceRedHat", "SourceVendor", "why"}}, map[string]bool{})
	if err == nil || !strings.Contains(err.Error(), "not generated") {
		t.Fatalf("err = %v, want a refusal", err)
	}
}

func TestExportedConstantsReadsOnlyExportedConstants(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.go")
	src := "package traust\n\ntype S string\n\nconst (\n\tSourceVendor S = \"vendor\"\n\tlower S = \"x\"\n)\n\nvar SourceVar = 1\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := exportedConstants([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	if !got["SourceVendor"] || got["lower"] || got["SourceVar"] {
		t.Fatalf("constants = %v", got)
	}
}
