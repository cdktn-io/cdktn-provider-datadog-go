// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationclaudecomplianceaccount


type IntegrationClaudeComplianceAccountAuthentication struct {
	// The bearer token authentication method configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_claude_compliance_account#claude_compliance_integration_account_bearer_token_auth IntegrationClaudeComplianceAccount#claude_compliance_integration_account_bearer_token_auth}
	ClaudeComplianceIntegrationAccountBearerTokenAuth *IntegrationClaudeComplianceAccountAuthenticationClaudeComplianceIntegrationAccountBearerTokenAuth `field:"optional" json:"claudeComplianceIntegrationAccountBearerTokenAuth" yaml:"claudeComplianceIntegrationAccountBearerTokenAuth"`
}

