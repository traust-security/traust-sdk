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

// ReviewItemStatus's constants carry their type name: when core's enums stopped sharing its values
// with another enum, oapi-codegen dropped the prefix and broke consumers compiling against them.
func TestReviewItemStatusKeepsItsTypeNamedConstants(t *testing.T) {
	statuses := map[ReviewItemStatus]string{
		ReviewItemStatusAccepted:         "accepted",
		ReviewItemStatusClosedUnreviewed: "closed_unreviewed",
		ReviewItemStatusConfirmed:        "confirmed",
		ReviewItemStatusPending:          "pending",
		ReviewItemStatusRejected:         "rejected",
	}
	for status, wire := range statuses {
		if string(status) != wire {
			t.Errorf("ReviewItemStatus %q, want %q", status, wire)
		}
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

// CvssChallenge.status became Core's ChallengeStatus component (core 66b32b66); the generator
// inlines it, so its type and constant names stay. CSAF's relationship categories carry their
// type name from the start, so a value another enum later shares can never rename them.
func TestCvssEnumsKeepTheirTypeNamedConstants(t *testing.T) {
	tests := []struct {
		name, got, want string
	}{
		{"CvssChallengeStatusApplied", string(CvssChallengeStatusApplied), "applied"},
		{"CvssChallengeStatusAwaitingSignoff", string(CvssChallengeStatusAwaitingSignoff), "awaiting_signoff"},
		{"CvssChallengeStatusAwaitingBase", string(CvssChallengeStatusAwaitingBase), "awaiting_base"},
		{"CvssProductRelationshipCategoryDefaultComponentOf", string(CvssProductRelationshipCategoryDefaultComponentOf), "default_component_of"},
		{"CvssProductRelationshipCategoryExternalComponentOf", string(CvssProductRelationshipCategoryExternalComponentOf), "external_component_of"},
		{"CvssProductRelationshipCategoryInstalledOn", string(CvssProductRelationshipCategoryInstalledOn), "installed_on"},
		{"CvssProductRelationshipCategoryInstalledWith", string(CvssProductRelationshipCategoryInstalledWith), "installed_with"},
		{"CvssProductRelationshipCategoryOptionalComponentOf", string(CvssProductRelationshipCategoryOptionalComponentOf), "optional_component_of"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("%s = %q, want %q", tt.name, tt.got, tt.want)
			}
		})
	}
}
