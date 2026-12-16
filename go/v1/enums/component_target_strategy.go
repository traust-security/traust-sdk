// Code generated from traust-contracts fbeed97aaef9a5324ec13acdfb88cc7c2a7659d1. DO NOT EDIT.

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
