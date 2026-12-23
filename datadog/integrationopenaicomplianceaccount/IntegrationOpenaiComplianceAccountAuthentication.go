// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaicomplianceaccount


type IntegrationOpenaiComplianceAccountAuthentication struct {
	// The bearer token authentication method configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#open_ai_compliance_integration_account_bearer_token_auth IntegrationOpenaiComplianceAccount#open_ai_compliance_integration_account_bearer_token_auth}
	OpenAiComplianceIntegrationAccountBearerTokenAuth *IntegrationOpenaiComplianceAccountAuthenticationOpenAiComplianceIntegrationAccountBearerTokenAuth `field:"optional" json:"openAiComplianceIntegrationAccountBearerTokenAuth" yaml:"openAiComplianceIntegrationAccountBearerTokenAuth"`
}

