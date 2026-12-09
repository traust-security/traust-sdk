package traust

import (
	"encoding/json"
	"testing"
)

// A fuzz crasher carrying a challenged vector may propose no severity (contracts#209), and the
// validation-fuzz view serves that as a null severity. The generated field must keep null apart
// from a value: decoding into a bare string enum would turn null into "", which reads as an
// invalid severity rather than no proposal.
func TestValidationFuzzCrasherSeverityKeepsNull(t *testing.T) {
	var none ValidationFuzzInsightCrasher
	if err := json.Unmarshal([]byte(`{"severity": null}`), &none); err != nil {
		t.Fatal(err)
	}
	if none.Severity != nil {
		t.Errorf("null severity decoded as %q, want nil", *none.Severity)
	}

	var proposed ValidationFuzzInsightCrasher
	if err := json.Unmarshal([]byte(`{"severity": "high"}`), &proposed); err != nil {
		t.Fatal(err)
	}
	if proposed.Severity == nil || *proposed.Severity != ValidationFuzzInsightCrasherSeverityHigh {
		t.Errorf("severity %v, want high", proposed.Severity)
	}

	out, err := json.Marshal(none)
	if err != nil {
		t.Fatal(err)
	}
	var round map[string]any
	if err := json.Unmarshal(out, &round); err != nil {
		t.Fatal(err)
	}
	if v, ok := round["severity"]; !ok || v != nil {
		t.Errorf("no proposal encodes severity as %v (present %v), want null", v, ok)
	}
}
