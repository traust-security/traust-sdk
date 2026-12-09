// Code generated from traust-contracts 16648239c90a5bf2c20643550afaffb234d52ece. DO NOT EDIT.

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
