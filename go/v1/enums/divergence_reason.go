// Code generated from traust-contracts e8ce2b572d0644c2faa14e2d1be667532a5f464b. DO NOT EDIT.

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
