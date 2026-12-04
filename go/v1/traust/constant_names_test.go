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
