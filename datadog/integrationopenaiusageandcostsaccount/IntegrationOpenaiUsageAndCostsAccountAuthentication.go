// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaiusageandcostsaccount


type IntegrationOpenaiUsageAndCostsAccountAuthentication struct {
	// The bearer token authentication method configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_usage_and_costs_account#open_ai_usage_and_costs_integration_account_bearer_token_auth IntegrationOpenaiUsageAndCostsAccount#open_ai_usage_and_costs_integration_account_bearer_token_auth}
	OpenAiUsageAndCostsIntegrationAccountBearerTokenAuth *IntegrationOpenaiUsageAndCostsAccountAuthenticationOpenAiUsageAndCostsIntegrationAccountBearerTokenAuth `field:"optional" json:"openAiUsageAndCostsIntegrationAccountBearerTokenAuth" yaml:"openAiUsageAndCostsIntegrationAccountBearerTokenAuth"`
}

