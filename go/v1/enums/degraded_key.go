// Code generated from traust-contracts 09a4c484ad93c0d9aec215dbc3deaaa9d779ed2e. DO NOT EDIT.

package enums

// DegradedKey — Common degraded coverage causes and audit counters. Registered feed and insight-view identifiers remain owned by their registries; Core validates those subjects without collapsing their counts into generic causes.
type DegradedKey string

const (
	DegradedKeyQuotaDeferred     DegradedKey = "quota-deferred"
	DegradedKeyUnsupportedHost   DegradedKey = "unsupported-host"
	DegradedKeyNoRepoUrl         DegradedKey = "no-repo-url"
	DegradedKeyNoCredentials     DegradedKey = "no-credentials"
	DegradedKeyUnreachable       DegradedKey = "unreachable"
	DegradedKeyError             DegradedKey = "error"
	DegradedKeyBanSuspected      DegradedKey = "ban-suspected"
	DegradedKeyNetworkSkipped    DegradedKey = "network-skipped"
	DegradedKeyDbMissing         DegradedKey = "db-missing"
	DegradedKeyDbStale           DegradedKey = "db-stale"
	DegradedKeyDbVersionMismatch DegradedKey = "db-version-mismatch"
	DegradedKeyFailed            DegradedKey = "failed"
	DegradedKeyUnverified        DegradedKey = "unverified"
)

// DegradedKeyValues returns all valid DegradedKey values.
func DegradedKeyValues() []DegradedKey {
	return []DegradedKey{
		DegradedKeyQuotaDeferred,
		DegradedKeyUnsupportedHost,
		DegradedKeyNoRepoUrl,
		DegradedKeyNoCredentials,
		DegradedKeyUnreachable,
		DegradedKeyError,
		DegradedKeyBanSuspected,
		DegradedKeyNetworkSkipped,
		DegradedKeyDbMissing,
		DegradedKeyDbStale,
		DegradedKeyDbVersionMismatch,
		DegradedKeyFailed,
		DegradedKeyUnverified,
	}
}
