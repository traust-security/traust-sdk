package traust

import (
	"encoding/json"
	"strings"
	"testing"
)

// A prepared triage item with no stated advisory rows encodes without "stated", as it did before
// core added the field; rows are encoded, and an absent or null "stated" decodes the same.
func TestTriageItemStatedIsOmittedWhenAbsent(t *testing.T) {
	rows := []StatedAdvisory{{Dependency: &FindingDependency{Advisory: "CVE-2024-0001", Module: "golang.org/x/net"}}}
	tests := []struct {
		name      string
		stated    *[]StatedAdvisory
		wantKey   bool
		wantInRaw string
	}{
		{name: "no stated rows", stated: nil},
		{name: "stated rows", stated: &rows, wantKey: true, wantInRaw: `"stated":[{`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := json.Marshal(TriageItem{Stated: tt.stated})
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(string(raw), `"stated"`); got != tt.wantKey {
				t.Fatalf("encoded %s: has stated = %v, want %v", raw, got, tt.wantKey)
			}
			if tt.wantInRaw != "" && !strings.Contains(string(raw), tt.wantInRaw) {
				t.Fatalf("encoded %s, want it to contain %s", raw, tt.wantInRaw)
			}
		})
	}
	decodes := []struct {
		name string
		body string
	}{
		{name: "stated absent", body: `{"finding":{},"occurrence":{}}`},
		{name: "stated null", body: `{"finding":{},"occurrence":{},"stated":null}`},
	}
	for _, tt := range decodes {
		t.Run(tt.name, func(t *testing.T) {
			var item TriageItem
			if err := json.Unmarshal([]byte(tt.body), &item); err != nil {
				t.Fatal(err)
			}
			if item.Stated != nil {
				t.Fatalf("stated = %v, want nil", *item.Stated)
			}
		})
	}
}
