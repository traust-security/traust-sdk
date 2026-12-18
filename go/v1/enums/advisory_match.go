// Code generated from traust-contracts 718dee87afd368370500258cfb006f355d7244ae. DO NOT EDIT.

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
