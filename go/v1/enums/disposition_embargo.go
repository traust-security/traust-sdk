// Code generated from traust-contracts a35e80a1cc42e923b2b436da60a7041c8212c0ba. DO NOT EDIT.

package enums

// DispositionEmbargo — Embargo handling assertion for a finding, under security team criteria (remote code execution, authentication bypass, privilege escalation, sensitive data exposure, network-accessible vulnerability). Orthogonal to the validity and resolution axes: an embargoed finding is still tracked on both, and an embargo assertion alone never changes finding state. Human-only, on the same identity-provider-verified footing as disposition.severity.
type DispositionEmbargo string

const (
	DispositionEmbargoRequired    DispositionEmbargo = "required"
	DispositionEmbargoActive      DispositionEmbargo = "active"
	DispositionEmbargoNotRequired DispositionEmbargo = "not_required"
	DispositionEmbargoUncertain   DispositionEmbargo = "uncertain"
)

// DispositionEmbargoValues returns all valid DispositionEmbargo values.
func DispositionEmbargoValues() []DispositionEmbargo {
	return []DispositionEmbargo{
		DispositionEmbargoRequired,
		DispositionEmbargoActive,
		DispositionEmbargoNotRequired,
		DispositionEmbargoUncertain,
	}
}
