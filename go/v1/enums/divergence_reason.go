// Code generated from traust-contracts 6375ba992b6e4877eb85d6e9ea9f8ea313507803. DO NOT EDIT.

package enums

// DivergenceReason — Operational vocabulary for traust.decision_divergence.reason: why a re-applied challenged vector no longer carries a metric of the decision that admitted it (D18). Core enforces new writes.
type DivergenceReason string

const (
	DivergenceReasonCommitMismatch  DivergenceReason = "commit_mismatch"
	DivergenceReasonVersionMismatch DivergenceReason = "version_mismatch"
	DivergenceReasonMetricAbsent    DivergenceReason = "metric_absent"
)

// DivergenceReasonValues returns all valid DivergenceReason values.
func DivergenceReasonValues() []DivergenceReason {
	return []DivergenceReason{
		DivergenceReasonCommitMismatch,
		DivergenceReasonVersionMismatch,
		DivergenceReasonMetricAbsent,
	}
}
