package traust

import (
	"encoding/json"
	"testing"
)

// Exported enum constants are a compatibility commitment: a value another enum later shares
// must never rename them. ReviewCaseKind's bare names lost their prefix-free form once, when
// core's CvssChallengeStatus took awaiting_signoff; consumers compile against these names.
func TestReviewCaseKindKeepsItsBareConstantNames(t *testing.T) {
	kinds := map[ReviewCaseKind]string{
		AwaitingSignoff:      "awaiting_signoff",
		Conflict:             "conflict",
		FpOverridden:         "fp_overridden",
		FpReassertionBlocked: "fp_reassertion_blocked",
		NeedsReview:          "needs_review",
	}
	for kind, wire := range kinds {
		if string(kind) != wire {
			t.Errorf("ReviewCaseKind %q, want %q", kind, wire)
		}
	}
	if string(CvssChallengeStatusAwaitingSignoff) != "awaiting_signoff" {
		t.Errorf("CvssChallengeStatusAwaitingSignoff = %q", CvssChallengeStatusAwaitingSignoff)
	}
}

// Core renamed the CVSS source red-hat to vendor. The retired names keep their own wire value, so
// they still match a record written before the rename and never a vendor statement.
func TestRetiredCvssSourceNamesKeepTheirWireValue(t *testing.T) {
	tests := []struct {
		name            string
		retired, vendor string
	}{
		{"CvssSource", string(CvssSourceRedHat), string(CvssSourceVendor)},
		{"FindingRecordsInsightCvssStatementSource", string(FindingRecordsInsightCvssStatementSourceRedHat), string(FindingRecordsInsightCvssStatementSourceVendor)},
		{"FindingRecordsInsightSelectedCvssSource", string(FindingRecordsInsightSelectedCvssSourceRedHat), string(FindingRecordsInsightSelectedCvssSourceVendor)},
		{"FindingsRollupInsightTopFindingCvssSource", string(FindingsRollupInsightTopFindingCvssSourceRedHat), string(FindingsRollupInsightTopFindingCvssSourceVendor)},
		{"FindingsTrendInsightAcceptedRiskCvssSource", string(FindingsTrendInsightAcceptedRiskCvssSourceRedHat), string(FindingsTrendInsightAcceptedRiskCvssSourceVendor)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.retired != "red-hat" || tt.vendor != "vendor" {
				t.Fatalf("retired %q, vendor %q; want red-hat and vendor", tt.retired, tt.vendor)
			}
		})
	}
}

func TestRetiredCvssSourceMatchesOnlyRecordsFromBeforeTheRename(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantRedHat bool
	}{
		{"a record written before the rename", `{"source":"red-hat","version":"3.1","vector":"CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H","document":"d"}`, true},
		{"another vendor's current statement", `{"source":"vendor","publisher":{"name":"Example Vendor","namespace":"https://vendor.example"},"version":"3.1","vector":"CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H","document":"d"}`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var statement CvssStatement
			if err := json.Unmarshal([]byte(tt.body), &statement); err != nil {
				t.Fatal(err)
			}
			if got := statement.Source == CvssSourceRedHat; got != tt.wantRedHat {
				t.Fatalf("source %q == CvssSourceRedHat is %v, want %v", statement.Source, got, tt.wantRedHat)
			}
		})
	}
}

// CSAF relationship categories carry their type name from the start, so no later enum renames them.
func TestCvssProductRelationshipCategoryIsNamespaced(t *testing.T) {
	tests := []struct {
		name     string
		category CvssProductRelationshipCategory
		wire     string
	}{
		{"default_component_of", CvssProductRelationshipCategoryDefaultComponentOf, "default_component_of"},
		{"external_component_of", CvssProductRelationshipCategoryExternalComponentOf, "external_component_of"},
		{"installed_on", CvssProductRelationshipCategoryInstalledOn, "installed_on"},
		{"installed_with", CvssProductRelationshipCategoryInstalledWith, "installed_with"},
		{"optional_component_of", CvssProductRelationshipCategoryOptionalComponentOf, "optional_component_of"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.category) != tt.wire {
				t.Fatalf("CvssProductRelationshipCategory %q, want %q", tt.category, tt.wire)
			}
		})
	}
}
