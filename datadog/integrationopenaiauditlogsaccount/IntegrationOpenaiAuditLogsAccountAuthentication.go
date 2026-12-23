// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaiauditlogsaccount


type IntegrationOpenaiAuditLogsAccountAuthentication struct {
	// The bearer token authentication method configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_audit_logs_account#open_ai_audit_logs_integration_account_bearer_token_auth IntegrationOpenaiAuditLogsAccount#open_ai_audit_logs_integration_account_bearer_token_auth}
	OpenAiAuditLogsIntegrationAccountBearerTokenAuth *IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuth `field:"optional" json:"openAiAuditLogsIntegrationAccountBearerTokenAuth" yaml:"openAiAuditLogsIntegrationAccountBearerTokenAuth"`
}

