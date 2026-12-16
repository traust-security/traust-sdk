// Code generated from traust-contracts 40e106bdb9b937d172aaa0e9738b11e79b89f78c. DO NOT EDIT.

package enums

// BackportStatus — Values of `backport_status` in backport-report.schema.json. Outcomes only: why a branch did not succeed is a separate vocabulary (`backport_stop_reason`), so a consumer gates on one word per branch.
type BackportStatus string

const (
	BackportStatusSucceeded BackportStatus = "succeeded"
	BackportStatusFailed    BackportStatus = "failed"
	BackportStatusSkipped   BackportStatus = "skipped"
)

// BackportStatusValues returns all valid BackportStatus values.
func BackportStatusValues() []BackportStatus {
	return []BackportStatus{
		BackportStatusSucceeded,
		BackportStatusFailed,
		BackportStatusSkipped,
	}
}
