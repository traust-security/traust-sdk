// Code generated from traust-contracts fbeed97aaef9a5324ec13acdfb88cc7c2a7659d1. DO NOT EDIT.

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
