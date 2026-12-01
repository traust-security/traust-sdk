// Code generated from traust-contracts 6fcceecbc15f473c7777c979dfc72b15e97b8add. DO NOT EDIT.

package enums

// ManifestCoverageReason — Why the SBOM tool could not resolve a dependency manifest. An unresolved manifest makes a package missing from the SBOM unknown, never absent.
type ManifestCoverageReason string

const (
	ManifestCoverageReasonNoLockfile          ManifestCoverageReason = "no-lockfile"
	ManifestCoverageReasonUnpinned            ManifestCoverageReason = "unpinned"
	ManifestCoverageReasonUnsupportedManifest ManifestCoverageReason = "unsupported-manifest"
)

// ManifestCoverageReasonValues returns all valid ManifestCoverageReason values.
func ManifestCoverageReasonValues() []ManifestCoverageReason {
	return []ManifestCoverageReason{
		ManifestCoverageReasonNoLockfile,
		ManifestCoverageReasonUnpinned,
		ManifestCoverageReasonUnsupportedManifest,
	}
}
