// Code generated from traust-contracts a35e80a1cc42e923b2b436da60a7041c8212c0ba. DO NOT EDIT.

package enums

// WorkLane — Operational vocabulary for traust_ops.run_order.lane; Core enforces new writes, while stored historical text remains readable.
type WorkLane string

const (
	WorkLaneFullAuditValidate    WorkLane = "full-audit+validate"
	WorkLaneFullAudit            WorkLane = "full-audit"
	WorkLaneImpactLane           WorkLane = "impact-lane"
	WorkLaneIacLane              WorkLane = "iac-lane"
	WorkLaneIacBaseline          WorkLane = "iac-baseline"
	WorkLaneReleasePassthrough   WorkLane = "release-passthrough"
	WorkLaneThreatModelReview    WorkLane = "threat-model-review"
	WorkLaneDepsLane             WorkLane = "deps-lane"
	WorkLaneDiffScan             WorkLane = "diff-scan"
	WorkLaneDiffScanQuarterly    WorkLane = "diff-scan-quarterly"
	WorkLaneThreatModelQuarterly WorkLane = "threat-model-quarterly"
	WorkLaneNone                 WorkLane = "none"
)

// WorkLaneValues returns all valid WorkLane values.
func WorkLaneValues() []WorkLane {
	return []WorkLane{
		WorkLaneFullAuditValidate,
		WorkLaneFullAudit,
		WorkLaneImpactLane,
		WorkLaneIacLane,
		WorkLaneIacBaseline,
		WorkLaneReleasePassthrough,
		WorkLaneThreatModelReview,
		WorkLaneDepsLane,
		WorkLaneDiffScan,
		WorkLaneDiffScanQuarterly,
		WorkLaneThreatModelQuarterly,
		WorkLaneNone,
	}
}
