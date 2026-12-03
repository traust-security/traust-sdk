// Code generated from traust-contracts b2fadbc6fd6481f0844d95e1e523870c33404988. DO NOT EDIT.

package types

import (
	"github.com/traust-security/traust-sdk/go/v1/enums"
)

type BackportReport struct {
	Footer           *string               `json:"footer,omitempty"`
	Metadata         BackportMetadata      `json:"metadata"`
	Notes            *string               `json:"notes,omitempty"`
	SourceFix        SourceFix             `json:"source_fix"`
	Summary          BackportReportSummary `json:"summary"`
	TargetBranches   []BranchResult        `json:"target_branches"`
	Title            string                `json:"title"`
	VerificationHint *VerificationHint     `json:"verification_hint,omitempty"`
}

type BackportMetadata struct {
	Additional     map[string]interface{} `json:"additional,omitempty"`
	Date           string                 `json:"date"`
	HarnessVersion string                 `json:"harness_version"`
	Language       *string                `json:"language,omitempty"`
	LogicalProduct *string                `json:"logical_product,omitempty"`
	Operator       *string                `json:"operator,omitempty"`
	Repository     string                 `json:"repository"`
}

type BackportReportCheck struct {
	Command         *string                       `json:"command,omitempty"`
	DurationSeconds *float64                      `json:"duration_seconds,omitempty"`
	LogPath         *string                       `json:"log_path,omitempty"`
	Name            string                        `json:"name"`
	Outcome         enums.RemediationCheckOutcome `json:"outcome"`
	Summary         *string                       `json:"summary,omitempty"`
}

type BackportReportSummary struct {
	Failed               int      `json:"failed"`
	Skipped              *int     `json:"skipped,omitempty"`
	Succeeded            int      `json:"succeeded"`
	Total                int      `json:"total"`
	TotalCostUsd         *float64 `json:"total_cost_usd,omitempty"`
	TotalDurationSeconds *float64 `json:"total_duration_seconds,omitempty"`
}

type BranchResult struct {
	BackportBranch    *string                   `json:"backport_branch,omitempty"`
	BackportCommit    *string                   `json:"backport_commit,omitempty"`
	Branch            string                    `json:"branch"`
	Checks            []BackportReportCheck     `json:"checks,omitempty"`
	CostUsd           *float64                  `json:"cost_usd,omitempty"`
	DurationSeconds   *float64                  `json:"duration_seconds,omitempty"`
	Error             *string                   `json:"error,omitempty"`
	HasPatch          *bool                     `json:"has_patch,omitempty"`
	PatchFilesChanged *int                      `json:"patch_files_changed,omitempty"`
	PatchPath         *string                   `json:"patch_path,omitempty"`
	PatchSha256       *string                   `json:"patch_sha256,omitempty"`
	PhaseReached      *string                   `json:"phase_reached,omitempty"`
	Status            enums.BackportStatus      `json:"status"`
	StopReason        *enums.BackportStopReason `json:"stop_reason,omitempty"`
	TokensUsed        *int                      `json:"tokens_used,omitempty"`
}

type SourceFix struct {
	Branch          string   `json:"branch"`
	Commit          string   `json:"commit"`
	Cwes            []string `json:"cwes,omitempty"`
	FindingRefs     []string `json:"finding_refs,omitempty"`
	ForkUrl         *string  `json:"fork_url,omitempty"`
	RemediationPath *string  `json:"remediation_path,omitempty"`
}

type VerificationHint struct {
	Branches            []VerificationHintBranchesItem `json:"branches,omitempty"`
	OriginalAuditReport *string                        `json:"original_audit_report,omitempty"`
	Repository          *string                        `json:"repository,omitempty"`
}

type VerificationHintBranchesItem struct {
	BackportBranch *string `json:"backport_branch,omitempty"`
	BackportCommit *string `json:"backport_commit,omitempty"`
	TargetBranch   string  `json:"target_branch"`
}
