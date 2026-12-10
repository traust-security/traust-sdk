package types_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"

	"github.com/traust-security/traust-sdk/go/v1/validate"
)

const gapped = `{"advisory":"CVE-2024-0001","module":"golang.org/x/net","ecosystem":"go","installed_version":"v0.33.0","classification":"version_not_in_range","evidence_level":"manifest","impact_artifact":"impact row: repo@abcdef0","gap":"undetermined"}`

// reportWith is minimalReport with one finding carrying finding's extra members and the given
// not_affected entries.
func reportWith(t *testing.T, finding, notAffected string) []byte {
	t.Helper()
	data, err := json.Marshal(minimalReport())
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	doc["findings"] = json.RawMessage(`[{"id":"FIND-001","fingerprint":"` + strings.Repeat("a", 64) + `","title":"Synthetic finding","severity":"low","description":"Synthetic finding description with sufficient detail for schema validation.","cwes":["CWE-1395"],"locations":[{"path":"go.mod"}],"remediation":"Upgrade the module past the fixed version."` + finding + `}]`)
	doc["findings_summary"] = json.RawMessage(`[{"severity":"critical","count":0,"finding_ids":[]},{"severity":"high","count":0,"finding_ids":[]},{"severity":"medium","count":0,"finding_ids":[]},{"severity":"low","count":1,"finding_ids":["FIND-001"]}]`)
	if notAffected != "" {
		doc["not_affected"] = json.RawMessage(`[` + notAffected + `]`)
	}
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// refusals lists every refusal in a validation error as "<instance location> <keyword>[ <property>]",
// read from the validator's structured error rather than its message text. A $ref adds nothing of
// its own: only its target's refusals count. A failed anyOf is one refusal; its children only say
// why each alternative failed, so they are not counted.
func refusals(err error) []string {
	var root *jsonschema.ValidationError
	if !errors.As(err, &root) {
		return nil
	}
	var out []string
	var walk func(*jsonschema.ValidationError)
	walk = func(e *jsonschema.ValidationError) {
		at := "/" + strings.Join(e.InstanceLocation, "/")
		switch k := e.ErrorKind.(type) {
		case *kind.Reference:
		case *kind.AnyOf:
			out = append(out, at+" anyOf")
			return
		case *kind.Required:
			for _, p := range k.Missing {
				out = append(out, at+" required "+p)
			}
		case *kind.AdditionalProperties:
			for _, p := range k.Properties {
				out = append(out, at+" additionalProperties "+p)
			}
		case *kind.Not:
			out = append(out, at+" not")
		default:
			if path := k.KeywordPath(); len(path) > 0 {
				out = append(out, at+" "+strings.Join(path, "/"))
			}
		}
		for _, cause := range e.Causes {
			walk(cause)
		}
	}
	walk(root)
	return out
}

// The report schema the SDK embeds (traust-contracts#213): a filed match's dependency may carry
// gap undetermined over the impact row it overrides, and nowhere else.
func TestReportDependencyGap(t *testing.T) {
	tests := []struct {
		name        string
		finding     string
		notAffected string
		wantRefusal string // the error's only refusal; empty means valid
	}{
		{name: "undetermined over an eliminating impact row", finding: `,"advisory_backed":true,"dependency":` + gapped},
		{name: "advisory_backed with no gap", finding: `,"advisory_backed":true,"dependency":{"advisory":"CVE-2024-0002","module":"golang.org/x/net"}`},
		{name: "a gap value the contract does not offer", finding: `,"dependency":` + strings.Replace(gapped, `"undetermined"`, `"applicable"`, 1), wantRefusal: "/findings/0/dependency/gap enum"},
		{name: "a gap without its impact row", finding: `,"dependency":{"advisory":"CVE-2024-0003","module":"x","classification":"version_not_in_range","gap":"undetermined"}`, wantRefusal: "/findings/0/dependency required impact_artifact"},
		{name: "a gap without the classification it overrides", finding: `,"dependency":{"advisory":"CVE-2024-0004","module":"x","impact_artifact":"impact row: repo@abcdef0","gap":"undetermined"}`, wantRefusal: "/findings/0/dependency required classification"},
		{name: "a gap over a classification that eliminates nothing", finding: `,"dependency":` + strings.Replace(gapped, "version_not_in_range", "affected", 1), wantRefusal: "/findings/0/dependency/classification anyOf"},
		{name: "a gap on a not_affected entry", notAffected: `{"dependency":` + gapped + `,"rationale":"At or past the fix in every source's range."}`, wantRefusal: "/not_affected/0/dependency not"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate.Validate("report", reportWith(t, tt.finding, tt.notAffected))
			if tt.wantRefusal == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			if got := refusals(err); !slices.Equal(got, []string{tt.wantRefusal}) {
				t.Fatalf("refusals %q, want %q (err %v)", got, tt.wantRefusal, err)
			}
		})
	}
}
