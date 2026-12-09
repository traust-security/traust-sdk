// Code generated from traust-contracts 09a4c484ad93c0d9aec215dbc3deaaa9d779ed2e. DO NOT EDIT.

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
