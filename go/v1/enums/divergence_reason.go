// Code generated from traust-contracts 16648239c90a5bf2c20643550afaffb234d52ece. DO NOT EDIT.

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
