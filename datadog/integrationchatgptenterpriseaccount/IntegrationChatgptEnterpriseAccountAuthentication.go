// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationchatgptenterpriseaccount


type IntegrationChatgptEnterpriseAccountAuthentication struct {
	// The bearer token authentication method configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_chatgpt_enterprise_account#chat_gpt_enterprise_integration_account_bearer_token_auth IntegrationChatgptEnterpriseAccount#chat_gpt_enterprise_integration_account_bearer_token_auth}
	ChatGptEnterpriseIntegrationAccountBearerTokenAuth *IntegrationChatgptEnterpriseAccountAuthenticationChatGptEnterpriseIntegrationAccountBearerTokenAuth `field:"optional" json:"chatGptEnterpriseIntegrationAccountBearerTokenAuth" yaml:"chatGptEnterpriseIntegrationAccountBearerTokenAuth"`
}

