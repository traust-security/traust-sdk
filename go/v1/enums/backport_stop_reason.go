// Code generated from traust-contracts 07580be5dfd580190058a844d4d4269fa6825e35. DO NOT EDIT.

package enums

// BackportStopReason — Values of `backport_stop_reason` in backport-report.schema.json. Why an Amalgamator backport run stopped before producing a backport on a branch; the pipeline mechanics that used to share the status vocabulary.
type BackportStopReason string

const (
	BackportStopReasonPipelineStop       BackportStopReason = "pipeline_stop"
	BackportStopReasonPipelineEscalation BackportStopReason = "pipeline_escalation"
	BackportStopReasonWorktreeError      BackportStopReason = "worktree_error"
	BackportStopReasonTimeout            BackportStopReason = "timeout"
	BackportStopReasonError              BackportStopReason = "error"
)

// BackportStopReasonValues returns all valid BackportStopReason values.
func BackportStopReasonValues() []BackportStopReason {
	return []BackportStopReason{
		BackportStopReasonPipelineStop,
		BackportStopReasonPipelineEscalation,
		BackportStopReasonWorktreeError,
		BackportStopReasonTimeout,
		BackportStopReasonError,
	}
}
