package validate

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func minimalValidReport() []byte {
	return []byte(`{
  "title": "Widget Security Assessment",
  "metadata": {
    "date": "2026-01-01",
    "scope": "unit test scope"
  },
  "executive_summary": {
    "prose": "This executive summary describes the security assessment outcome in sufficient detail.",
    "severity_counts": {
      "critical": 0,
      "high": 0,
      "medium": 0,
      "low": 0,
      "informational": 0
    }
  },
  "severity_criteria": [
    {"level": "critical", "definition": "Critical severity definition text."},
    {"level": "high", "definition": "High severity definition text here."},
    {"level": "medium", "definition": "Medium severity definition text."},
    {"level": "low", "definition": "Low severity definition text here."}
  ],
  "findings": [],
  "findings_summary": [
    {"severity": "critical", "count": 0, "finding_ids": []},
    {"severity": "high", "count": 0, "finding_ids": []},
    {"severity": "medium", "count": 0, "finding_ids": []},
    {"severity": "low", "count": 0, "finding_ids": []}
  ],
  "remediation_roadmap": [
    {
      "priority": "P1",
      "action": "Remediate identified issues promptly.",
      "addresses": ["none"]
    }
  ]
}`)
}

func minimalValidLayer() []byte {
	return []byte(`{
  "metadata": {
    "audit_report": "test-widget-security-audit.json",
    "repository": "https://example.com/repo",
    "created": "2026-06-01T00:00:00+00:00",
    "harness_version": "0.48.0"
  },
  "events": [],
  "needs_review": []
}`)
}

func TestValidateValidReport(t *testing.T) {
	if err := Validate("report", minimalValidReport()); err != nil {
		t.Fatalf("Validate(report): %v", err)
	}
}

func TestValidateInvalidReport(t *testing.T) {
	invalid := []byte(`{
  "title": "Widget Security Assessment",
  "metadata": {
    "scope": "unit test scope"
  }
}`)
	if err := Validate("report", invalid); err == nil {
		t.Fatal("expected validation error for report missing required fields")
	}
}

func TestValidateUnknownSchema(t *testing.T) {
	if err := Validate("not-a-schema", []byte(`{}`)); err == nil {
		t.Fatal("expected error for unknown schema")
	}
}

func TestSchemaNames(t *testing.T) {
	names := SchemaNames()
	for _, want := range []string{"report", "layer", "triage"} {
		if !slices.Contains(names, want) {
			t.Fatalf("SchemaNames() missing %q; got %v", want, names)
		}
	}
}

func TestCompiledSchemaValidation(t *testing.T) {
	compiled := MustCompile("layer")

	if err := compiled.Validate(minimalValidLayer()); err != nil {
		t.Fatalf("valid layer: %v", err)
	}

	invalid := []byte(`{"events": [], "needs_review": []}`)
	if err := compiled.Validate(invalid); err == nil {
		t.Fatal("expected validation error for layer missing metadata")
	}
}

// Regression guard for the compiler config, not the schemas: without
// AssertFormat a declared "format" accepts every string.
func TestFormatIsAsserted(t *testing.T) {
	body := func(date string) []byte {
		return []byte(`{"metadata":{"date":"` + date + `"}}`)
	}
	flagged := func(data []byte) bool {
		err := ValidateBytes("verification", data)
		return err != nil && strings.Contains(err.Error(), "/metadata/date")
	}

	if flagged(body("2026-07-09")) {
		t.Error("a conforming date must not be flagged")
	}
	for _, bad := range []string{"banana", "2026-07-09T00:00:00Z", "2026-13-45"} {
		if !flagged(body(bad)) {
			t.Errorf("%q should fail `format: date` — is AssertFormat still set?", bad)
		}
	}
}

func TestValidateComponentTarget(t *testing.T) {
	manifest := func(purl, commit, verification string) []byte {
		return []byte(`{
  "artifact": "run-manifest",
  "component_target": {
    "purl": "` + purl + `",
    "repository": "https://forge.example.invalid/example-org/synthetic-repository",
    "commit": "` + commit + `",
    "module_path": ".",
    "verification": ` + verification + `
  }
}`)
	}
	const purl = "pkg:maven/org.example/synthetic-component@1.0.0"
	sha1 := strings.Repeat("a", 40)
	sha256 := strings.Repeat("a", 64)
	withProvenance := `{
      "strategy": "external_provenance",
      "manifest_paths": ["pom.xml"],
      "provenance": {
        "source": "https://provenance.example.invalid/v1",
        "ref": "attestation:build-42",
        "digest": "sha256:` + strings.Repeat("b", 64) + `"
      }
    }`
	withoutProvenance := `{"strategy": "external_provenance", "manifest_paths": ["pom.xml"]}`
	cases := []struct {
		name  string
		doc   []byte
		valid bool
	}{
		{"external provenance at a SHA-256 commit", manifest(purl, sha256, withProvenance), true},
		{"external provenance at a SHA-1 commit", manifest(purl, sha1, withProvenance), true},
		{"external provenance without its provenance object", manifest(purl, sha256, withoutProvenance), false},
		{"a PURL with unencoded whitespace", manifest("pkg:maven/org.example/synthetic component@1.0.0", sha256, withProvenance), false},
		{"a commit with a trailing newline", manifest(purl, sha1+`\n`, withProvenance), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := Validate("run-manifest", tc.doc)
			if tc.valid && err != nil {
				t.Fatalf("Validate(run-manifest) rejected a valid target: %v", err)
			}
			if !tc.valid && err == nil {
				t.Fatal("Validate(run-manifest) accepted an invalid target")
			}
		})
	}
}

func TestValidateReportMetadataTarget(t *testing.T) {
	report := func(t *testing.T, purl string) []byte {
		t.Helper()
		var doc map[string]any
		if err := json.Unmarshal(minimalValidReport(), &doc); err != nil {
			t.Fatal(err)
		}
		commit := strings.Repeat("c", 40)
		metadata := doc["metadata"].(map[string]any)
		metadata["repository"] = "https://forge.example.invalid/example-org/synthetic-repository"
		metadata["commit"] = commit
		metadata["target"] = map[string]any{
			"purl":        purl,
			"repository":  "https://forge.example.invalid/example-org/synthetic-repository",
			"commit":      commit,
			"module_path": ".",
			"verification": map[string]any{
				"strategy":       "workspace_package",
				"manifest_paths": []string{"pom.xml"},
			},
		}
		out, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	cases := []struct {
		name  string
		purl  string
		valid bool
	}{
		{"a versioned PURL", "pkg:maven/org.example/synthetic-component@1.0.0", true},
		{"a PURL with unencoded whitespace", "pkg:maven/org.example/synthetic component@1.0.0", false},
		{"a PURL with a trailing newline", "pkg:maven/org.example/synthetic-component@1.0.0\n", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := Validate("report", report(t, tc.purl))
			if tc.valid && err != nil {
				t.Fatalf("Validate(report) rejected a valid metadata.target: %v", err)
			}
			if !tc.valid && err == nil {
				t.Fatal("Validate(report) accepted an invalid metadata.target")
			}
		})
	}
}

func TestValidateReportFingerprintIsOptional(t *testing.T) {
	report := func(t *testing.T, fingerprint, algo string) []byte {
		t.Helper()
		var doc map[string]any
		if err := json.Unmarshal(minimalValidReport(), &doc); err != nil {
			t.Fatal(err)
		}
		doc["metadata"].(map[string]any)["additional"] = map[string]any{"harness_version": "0.1.0-abc1234"}
		finding := map[string]any{
			"id": "WIDGET-abc1234-001", "title": "SQL built from a request parameter", "severity": "high",
			"cwes":        []string{"CWE-89"},
			"locations":   []map[string]string{{"path": "pkg/store/query.go", "lines": "10-12"}},
			"description": "The orderBy parameter is concatenated into the query string.",
			"remediation": "Bind the column from an allowlist.",
		}
		if fingerprint != "" {
			finding["fingerprint"] = fingerprint
		}
		if algo != "" {
			finding["fingerprint_algo"] = algo
		}
		doc["findings"] = []map[string]any{finding}
		out, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	cases := []struct {
		name        string
		fingerprint string
		algo        string
		valid       bool
	}{
		{"no fingerprint on a harness-versioned report", "", "", true},
		{"a well-formed stated fingerprint", strings.Repeat("a", 64), "v3", true},
		{"a malformed stated fingerprint", "not-a-digest", "", false},
		{"an algorithm without its fingerprint", "", "v3", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := Validate("report", report(t, tc.fingerprint, tc.algo))
			if tc.valid && err != nil {
				t.Fatalf("Validate(report) refused it: %v", err)
			}
			if !tc.valid && err == nil {
				t.Fatal("Validate(report) accepted it")
			}
		})
	}
}

func triageNaming(t *testing.T, algo string) []byte {
	t.Helper()
	doc := map[string]any{
		"triage_completed": "2026-01-02",
		"triage_context": map[string]any{
			"environment": "Synthetic test environment", "votes_per_finding": 1,
			"repo": "repo", "harness_version": "0.1.0",
		},
		"summary": map[string]any{
			"input_count": 1, "true_positives": 1, "hardening": 0, "false_positives": 0,
			"undetermined": 0, "duplicates": 0,
			"by_severity": map[string]any{"critical": 0, "high": 1, "medium": 0, "low": 0},
		},
		"findings": []any{map[string]any{
			"id": "f001", "title": "A reported advisory match", "verdict": "true_positive",
			"fingerprint": strings.Repeat("e", 64), "fingerprint_algo": algo,
		}},
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// A triage verdict names its finding by an identity traust-core issues: a path recipe (v1, v2,
// v3) or an advisory-keyed one (exposure-v1), traust-contracts#234.
func TestTriageVerdictNamesAPathOrAnAdvisoryKeyedIdentity(t *testing.T) {
	cases := []struct {
		name  string
		algo  string
		valid bool
	}{
		{name: "path recipe v1", algo: "v1", valid: true},
		{name: "path recipe v2", algo: "v2", valid: true},
		{name: "path recipe v3", algo: "v3", valid: true},
		{name: "advisory-keyed exposure-v1", algo: "exposure-v1", valid: true},
		{name: "no exposure-v2 recipe", algo: "exposure-v2"},
		{name: "no path recipe past v3", algo: "v4"},
		{name: "trailing newline", algo: "v3\n"},
		{name: "unversioned exposure", algo: "exposure"},
		{name: "empty", algo: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := Validate("triage", triageNaming(t, tc.algo))
			if tc.valid && err != nil {
				t.Fatalf("%q refused: %v", tc.algo, err)
			}
			if !tc.valid && err == nil {
				t.Fatalf("%q validated", tc.algo)
			}
		})
	}
}
