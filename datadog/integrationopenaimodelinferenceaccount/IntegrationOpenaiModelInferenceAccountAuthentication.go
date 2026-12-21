// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaimodelinferenceaccount


type IntegrationOpenaiModelInferenceAccountAuthentication struct {
	// The bearer token authentication method configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_openai_model_inference_account#open_ai_model_inference_integration_account_bearer_token_auth IntegrationOpenaiModelInferenceAccount#open_ai_model_inference_integration_account_bearer_token_auth}
	OpenAiModelInferenceIntegrationAccountBearerTokenAuth *IntegrationOpenaiModelInferenceAccountAuthenticationOpenAiModelInferenceIntegrationAccountBearerTokenAuth `field:"optional" json:"openAiModelInferenceIntegrationAccountBearerTokenAuth" yaml:"openAiModelInferenceIntegrationAccountBearerTokenAuth"`
}

