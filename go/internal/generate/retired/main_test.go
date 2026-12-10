package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const generatedSource = `package traust

type Source string

type Other string

const (
	SourceVendor Source = "vendor"
	SourceNist   Source = "nist"
	lower        Source = "x"
	OtherVendor  Other  = "vendor"
)

var SourceVar = 1
`

func readSource(t *testing.T, src string) declared {
	t.Helper()
	path := filepath.Join(t.TempDir(), "x.go")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := readGenerated([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestRenderKeepsTheRetiredTypeAndWireValue(t *testing.T) {
	out, err := render([]retiredConst{{"SourceRedHat", "Source", "red-hat", "SourceVendor", "red-hat became vendor"}}, readSource(t, generatedSource))
	if err != nil {
		t.Fatal(err)
	}
	want := "// Deprecated: red-hat became vendor. Current statements carry SourceVendor.\nconst SourceRedHat Source = \"red-hat\"\n"
	if !strings.Contains(string(out), want) {
		t.Fatalf("output lacks the retired constant:\n%s", out)
	}
}

func TestRenderRefusesAStaleTable(t *testing.T) {
	tests := []struct {
		name    string
		entry   retiredConst
		source  string
		wantErr string
	}{
		{"retired name generated again", retiredConst{"SourceNist", "Source", "red-hat", "SourceVendor", "why"}, generatedSource, "generated again"},
		{"type no longer generated", retiredConst{"GoneRedHat", "Gone", "red-hat", "SourceVendor", "why"}, generatedSource, "type Gone is not generated"},
		{"replacement no longer generated", retiredConst{"SourceRedHat", "Source", "red-hat", "SourceMissing", "why"}, generatedSource, "is not a generated Source"},
		{"replacement of another type", retiredConst{"SourceRedHat", "Source", "red-hat", "OtherVendor", "why"}, generatedSource, "OtherVendor replaces SourceRedHat but is not a generated Source"},
		{"wire value generated again", retiredConst{"SourceOldNist", "Source", "nist", "SourceVendor", "why"}, generatedSource, `value "nist" is still generated as SourceNist`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := render([]retiredConst{tt.entry}, readSource(t, tt.source))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %v, want one containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestReadGeneratedReadsExportedConstantsWithTypeAndValue(t *testing.T) {
	d := readSource(t, generatedSource)
	if got := d.constants["SourceVendor"]; got != [2]string{"Source", "vendor"} {
		t.Fatalf("SourceVendor = %v", got)
	}
	if _, ok := d.constants["lower"]; ok {
		t.Fatal("an unexported constant was read")
	}
	if _, ok := d.constants["SourceVar"]; ok {
		t.Fatal("a variable was read as a constant")
	}
	if !d.types["Source"] {
		t.Fatal("type Source was not read")
	}
}

func TestReadGeneratedNamesTheStepAndFileOnAParseFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.gen.go")
	if err := os.WriteFile(path, []byte("package traust\n\nconst (\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := readGenerated([]string{path})
	if err == nil || !strings.Contains(err.Error(), "retired: reading the generated declarations in "+path) {
		t.Fatalf("err = %v, want one naming the step and %s", err, path)
	}
}
