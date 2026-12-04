package main

import "testing"

func checkDef() *SchemaNode {
	return &SchemaNode{Properties: map[string]*SchemaNode{"name": {Type: "string"}}}
}

// A schema that sorts first and defines the same $defs key must not take a
// published struct name: remediation keeps Check, and the newcomer is prefixed.
func TestAPublishedDefNameSurvivesAnEarlierSortingSchema(t *testing.T) {
	schemas := map[string]*SchemaFile{
		"backport-report.schema.json": {Filename: "backport-report.schema.json", Defs: map[string]*SchemaNode{"check": checkDef()}},
		"remediation.schema.json":     {Filename: "remediation.schema.json", Defs: map[string]*SchemaNode{"check": checkDef()}},
	}
	registry := newTypeRegistry()
	registry.build(schemas)
	if got := registry.defNames["remediation.schema.json#check"]; got != "Check" {
		t.Fatalf("remediation's check is %q, want the published Check", got)
	}
	if got := registry.defNames["backport-report.schema.json#check"]; got != "BackportReportCheck" {
		t.Fatalf("backport-report's check is %q, want BackportReportCheck", got)
	}
}
