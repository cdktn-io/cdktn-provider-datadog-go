// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaicodexaccount


type IntegrationOpenaiCodexAccountSettings struct {
	// ID of the Codex workspace to collect data from.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_openai_codex_account#codex_workspace_id IntegrationOpenaiCodexAccount#codex_workspace_id}
	CodexWorkspaceId *string `field:"required" json:"codexWorkspaceId" yaml:"codexWorkspaceId"`
}

