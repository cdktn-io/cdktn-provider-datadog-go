// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaicomplianceaccount


type IntegrationOpenaiComplianceAccountSettings struct {
	// ID of the ChatGPT workspace (a UUID), shown under **Workspace details** in the ChatGPT workspace settings.
	//
	// Use the workspace ID, not the organization ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#openai_compliance_workspace_id IntegrationOpenaiComplianceAccount#openai_compliance_workspace_id}
	OpenaiComplianceWorkspaceId *string `field:"required" json:"openaiComplianceWorkspaceId" yaml:"openaiComplianceWorkspaceId"`
}

