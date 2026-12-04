// Code generated from traust-contracts bffa9c0ddd021eceb5a1cb23870626332df2be4c. DO NOT EDIT.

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
