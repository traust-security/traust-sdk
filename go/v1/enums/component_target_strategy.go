// Code generated from traust-contracts a35e80a1cc42e923b2b436da60a7041c8212c0ba. DO NOT EDIT.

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
