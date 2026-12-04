// Code generated from traust-contracts 5aa48a99b822e5daf73a1b6ba52fd6bae6c906fa. DO NOT EDIT.

package enums

// ImpactTier — Which analysis tiers were executed.
type ImpactTier string

const (
	ImpactTierL1             ImpactTier = "L1"
	ImpactTierL4             ImpactTier = "L4"
	ImpactTierGovulncheck    ImpactTier = "govulncheck"
	ImpactTierFeaturePattern ImpactTier = "feature_pattern"
	ImpactTierBinaryScan     ImpactTier = "binary_scan"
	ImpactTierManifestScan   ImpactTier = "manifest_scan"
	ImpactTierSourceScan     ImpactTier = "source_scan"
	ImpactTierSbomCrossCheck ImpactTier = "sbom_cross_check"
)

// ImpactTierValues returns all valid ImpactTier values.
func ImpactTierValues() []ImpactTier {
	return []ImpactTier{
		ImpactTierL1,
		ImpactTierL4,
		ImpactTierGovulncheck,
		ImpactTierFeaturePattern,
		ImpactTierBinaryScan,
		ImpactTierManifestScan,
		ImpactTierSourceScan,
		ImpactTierSbomCrossCheck,
	}
}
