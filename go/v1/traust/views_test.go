package traust

import (
	"encoding/json"
	"testing"
)

// A fuzz crasher carrying a challenged vector may propose no severity (contracts#209): the view
// serves null, which a bare string enum would decode as "", an invalid severity, not no proposal.
func TestValidationFuzzCrasherSeverityKeepsNull(t *testing.T) {
	high := ValidationFuzzInsightCrasherSeverityHigh
	tests := []struct {
		name string
		body string
		want *ValidationFuzzInsightCrasherSeverity
		wire any
	}{
		{name: "no proposal", body: `{"severity": null}`, want: nil, wire: nil},
		{name: "a proposal", body: `{"severity": "high"}`, want: &high, wire: "high"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var crasher ValidationFuzzInsightCrasher
			if err := json.Unmarshal([]byte(tt.body), &crasher); err != nil {
				t.Fatal(err)
			}
			if (crasher.Severity == nil) != (tt.want == nil) || (tt.want != nil && *crasher.Severity != *tt.want) {
				t.Fatalf("severity %v, want %v", crasher.Severity, tt.want)
			}
			out, err := json.Marshal(crasher)
			if err != nil {
				t.Fatal(err)
			}
			var round map[string]any
			if err := json.Unmarshal(out, &round); err != nil {
				t.Fatal(err)
			}
			if got, ok := round["severity"]; !ok || got != tt.wire {
				t.Errorf("encodes severity as %v (present %v), want %v", got, ok, tt.wire)
			}
		})
	}
}
