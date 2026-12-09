package traust

import "testing"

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

// Core renamed the CVSS source red-hat to vendor; the old names stay as deprecated aliases.
func TestRetiredCvssSourceNamesAliasVendor(t *testing.T) {
	pairs := map[string][2]string{
		"CvssSource":                         {string(CvssSourceRedHat), string(CvssSourceVendor)},
		"FindingRecordsInsightCvssStatement": {string(FindingRecordsInsightCvssStatementSourceRedHat), string(FindingRecordsInsightCvssStatementSourceVendor)},
		"FindingRecordsInsightSelectedCvss":  {string(FindingRecordsInsightSelectedCvssSourceRedHat), string(FindingRecordsInsightSelectedCvssSourceVendor)},
		"FindingsRollupInsightTopFinding":    {string(FindingsRollupInsightTopFindingCvssSourceRedHat), string(FindingsRollupInsightTopFindingCvssSourceVendor)},
		"FindingsTrendInsightAcceptedRisk":   {string(FindingsTrendInsightAcceptedRiskCvssSourceRedHat), string(FindingsTrendInsightAcceptedRiskCvssSourceVendor)},
	}
	for owner, p := range pairs {
		if p[0] != p[1] || p[1] != "vendor" {
			t.Errorf("%s: retired %q, vendor %q", owner, p[0], p[1])
		}
	}
	var _ CvssSource = CvssSourceRedHat
}

// CSAF relationship categories carry their type name from the start, so no later enum renames them.
func TestCvssProductRelationshipCategoryIsNamespaced(t *testing.T) {
	categories := map[CvssProductRelationshipCategory]string{
		CvssProductRelationshipCategoryDefaultComponentOf:  "default_component_of",
		CvssProductRelationshipCategoryExternalComponentOf: "external_component_of",
		CvssProductRelationshipCategoryInstalledOn:         "installed_on",
		CvssProductRelationshipCategoryInstalledWith:       "installed_with",
		CvssProductRelationshipCategoryOptionalComponentOf: "optional_component_of",
	}
	for category, wire := range categories {
		if string(category) != wire {
			t.Errorf("CvssProductRelationshipCategory %q, want %q", category, wire)
		}
	}
}
