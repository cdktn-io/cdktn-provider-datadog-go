// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationanthropicusageandcostsaccount


type IntegrationAnthropicUsageAndCostsAccountAuthentication struct {
	// The bearer token authentication method configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_anthropic_usage_and_costs_account#anthropic_usage_and_costs_integration_account_bearer_token_auth IntegrationAnthropicUsageAndCostsAccount#anthropic_usage_and_costs_integration_account_bearer_token_auth}
	AnthropicUsageAndCostsIntegrationAccountBearerTokenAuth *IntegrationAnthropicUsageAndCostsAccountAuthenticationAnthropicUsageAndCostsIntegrationAccountBearerTokenAuth `field:"optional" json:"anthropicUsageAndCostsIntegrationAccountBearerTokenAuth" yaml:"anthropicUsageAndCostsIntegrationAccountBearerTokenAuth"`
}

