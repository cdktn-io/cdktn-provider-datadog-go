// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaicodexaccount


type IntegrationOpenaiCodexAccountAuthentication struct {
	// The bearer token authentication method configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_openai_codex_account#open_ai_codex_integration_account_bearer_token_auth IntegrationOpenaiCodexAccount#open_ai_codex_integration_account_bearer_token_auth}
	OpenAiCodexIntegrationAccountBearerTokenAuth *IntegrationOpenaiCodexAccountAuthenticationOpenAiCodexIntegrationAccountBearerTokenAuth `field:"optional" json:"openAiCodexIntegrationAccountBearerTokenAuth" yaml:"openAiCodexIntegrationAccountBearerTokenAuth"`
}

