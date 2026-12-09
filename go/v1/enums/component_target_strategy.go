// Code generated from traust-contracts 09a4c484ad93c0d9aec215dbc3deaaa9d779ed2e. DO NOT EDIT.

package enums

// ComponentTargetStrategy — Deterministic resolution strategy that verified a component PURL against a pinned repository tree.
type ComponentTargetStrategy string

const (
	ComponentTargetStrategySharedRelease      ComponentTargetStrategy = "shared_release"
	ComponentTargetStrategyPackageRelease     ComponentTargetStrategy = "package_release"
	ComponentTargetStrategyWorkspacePackage   ComponentTargetStrategy = "workspace_package"
	ComponentTargetStrategyExternalProvenance ComponentTargetStrategy = "external_provenance"
)

// ComponentTargetStrategyValues returns all valid ComponentTargetStrategy values.
func ComponentTargetStrategyValues() []ComponentTargetStrategy {
	return []ComponentTargetStrategy{
		ComponentTargetStrategySharedRelease,
		ComponentTargetStrategyPackageRelease,
		ComponentTargetStrategyWorkspacePackage,
		ComponentTargetStrategyExternalProvenance,
	}
}
