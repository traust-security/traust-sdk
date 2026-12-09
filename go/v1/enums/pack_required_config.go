// Code generated from traust-contracts 09a4c484ad93c0d9aec215dbc3deaaa9d779ed2e. DO NOT EDIT.

package enums

// PackRequiredConfig — Config a pack asset can require: traust.yaml top-level keys (traust.schema.json) plus model-registry for model-registry.yaml.
type PackRequiredConfig string

const (
	PackRequiredConfigHome             PackRequiredConfig = "home"
	PackRequiredConfigDatabase         PackRequiredConfig = "database"
	PackRequiredConfigArtifacts        PackRequiredConfig = "artifacts"
	PackRequiredConfigRetention        PackRequiredConfig = "retention"
	PackRequiredConfigProcess          PackRequiredConfig = "process"
	PackRequiredConfigHttp             PackRequiredConfig = "http"
	PackRequiredConfigLogging          PackRequiredConfig = "logging"
	PackRequiredConfigRating           PackRequiredConfig = "rating"
	PackRequiredConfigReview           PackRequiredConfig = "review"
	PackRequiredConfigLedger           PackRequiredConfig = "ledger"
	PackRequiredConfigIdentity         PackRequiredConfig = "identity"
	PackRequiredConfigRecording        PackRequiredConfig = "recording"
	PackRequiredConfigAllowedRepoHosts PackRequiredConfig = "allowed_repo_hosts"
	PackRequiredConfigForgeHosts       PackRequiredConfig = "forge_hosts"
	PackRequiredConfigForgeTokens      PackRequiredConfig = "forge_tokens"
	PackRequiredConfigBudgets          PackRequiredConfig = "budgets"
	PackRequiredConfigRemediation      PackRequiredConfig = "remediation"
	PackRequiredConfigCampaign         PackRequiredConfig = "campaign"
	PackRequiredConfigCompliance       PackRequiredConfig = "compliance"
	PackRequiredConfigFeeds            PackRequiredConfig = "feeds"
	PackRequiredConfigExecution        PackRequiredConfig = "execution"
	PackRequiredConfigLocations        PackRequiredConfig = "locations"
	PackRequiredConfigOverrides        PackRequiredConfig = "overrides"
	PackRequiredConfigImpact           PackRequiredConfig = "impact"
	PackRequiredConfigModelRegistry    PackRequiredConfig = "model-registry"
)

// PackRequiredConfigValues returns all valid PackRequiredConfig values.
func PackRequiredConfigValues() []PackRequiredConfig {
	return []PackRequiredConfig{
		PackRequiredConfigHome,
		PackRequiredConfigDatabase,
		PackRequiredConfigArtifacts,
		PackRequiredConfigRetention,
		PackRequiredConfigProcess,
		PackRequiredConfigHttp,
		PackRequiredConfigLogging,
		PackRequiredConfigRating,
		PackRequiredConfigReview,
		PackRequiredConfigLedger,
		PackRequiredConfigIdentity,
		PackRequiredConfigRecording,
		PackRequiredConfigAllowedRepoHosts,
		PackRequiredConfigForgeHosts,
		PackRequiredConfigForgeTokens,
		PackRequiredConfigBudgets,
		PackRequiredConfigRemediation,
		PackRequiredConfigCampaign,
		PackRequiredConfigCompliance,
		PackRequiredConfigFeeds,
		PackRequiredConfigExecution,
		PackRequiredConfigLocations,
		PackRequiredConfigOverrides,
		PackRequiredConfigImpact,
		PackRequiredConfigModelRegistry,
	}
}
