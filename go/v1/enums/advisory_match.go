// Code generated from traust-contracts 6375ba992b6e4877eb85d6e9ea9f8ea313507803. DO NOT EDIT.

package enums

// AdvisoryMatch — Finding.advisory_match: how a scanner-matched advisory was bound to the finding. Checked at intake, never a database constraint: historical stored values remain readable.
type AdvisoryMatch string

const (
	AdvisoryMatchConfirmed AdvisoryMatch = "confirmed"
	AdvisoryMatchProbable  AdvisoryMatch = "probable"
)

// AdvisoryMatchValues returns all valid AdvisoryMatch values.
func AdvisoryMatchValues() []AdvisoryMatch {
	return []AdvisoryMatch{
		AdvisoryMatchConfirmed,
		AdvisoryMatchProbable,
	}
}
