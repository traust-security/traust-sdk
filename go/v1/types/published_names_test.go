package types_test

import (
	"testing"

	"github.com/traust-security/traust-sdk/go/v1/types"
)

// A consumer that builds a remediation's checks as []types.Check keeps
// compiling when a later schema (the backport report) defines its own check.
func TestARemediationIsStillBuiltFromTypesCheck(t *testing.T) {
	remediation := types.Remediation{Checks: []types.Check{{Command: "go test ./...", Name: "unit"}}}
	if remediation.Checks[0].Command != "go test ./..." {
		t.Fatalf("checks = %+v", remediation.Checks)
	}
	var backport types.BackportReportCheck
	_ = backport
}
