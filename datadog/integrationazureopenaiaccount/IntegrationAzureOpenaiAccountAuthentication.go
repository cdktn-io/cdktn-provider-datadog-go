// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationazureopenaiaccount


type IntegrationAzureOpenaiAccountAuthentication struct {
	// The bearer token authentication method configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_azure_openai_account#azure_open_ai_integration_account_bearer_token_auth IntegrationAzureOpenaiAccount#azure_open_ai_integration_account_bearer_token_auth}
	AzureOpenAiIntegrationAccountBearerTokenAuth *IntegrationAzureOpenaiAccountAuthenticationAzureOpenAiIntegrationAccountBearerTokenAuth `field:"optional" json:"azureOpenAiIntegrationAccountBearerTokenAuth" yaml:"azureOpenAiIntegrationAccountBearerTokenAuth"`
}

