// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationchatgptenterpriseaccount


type IntegrationChatgptEnterpriseAccountAuthenticationChatGptEnterpriseIntegrationAccountBearerTokenAuth struct {
	// The authentication method type. Valid values are `bearer_token`. Defaults to `"bearer_token"`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_chatgpt_enterprise_account#auth_type IntegrationChatgptEnterpriseAccount#auth_type}
	AuthType *string `field:"optional" json:"authType" yaml:"authType"`
	// ChatGPT Enterprise admin API key with the **Costs** permission set to **Read** and every other permission category set to **None**.
	//
	// Create it in the [OpenAI Admin Console](https://admin.openai.com/credentials?tab=admin-keys) of your ChatGPT Enterprise workspace, not in the API Platform admin-key console. Exactly one of `token` or `token_wo` must be set. Prefer `token_wo`, which Terraform 1.11+ keeps out of state; this attribute is stored in Terraform state.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_chatgpt_enterprise_account#token IntegrationChatgptEnterpriseAccount#token}
	Token *string `field:"optional" json:"token" yaml:"token"`
	// ChatGPT Enterprise admin API key with the **Costs** permission set to **Read** and every other permission category set to **None**.
	//
	// Create it in the [OpenAI Admin Console](https://admin.openai.com/credentials?tab=admin-keys) of your ChatGPT Enterprise workspace, not in the API Platform admin-key console. This write-only value is not stored in Terraform state. Requires Terraform 1.11+.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_chatgpt_enterprise_account#token_wo IntegrationChatgptEnterpriseAccount#token_wo}
	TokenWo *string `field:"optional" json:"tokenWo" yaml:"tokenWo"`
	// Version trigger for token_wo rotation. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_chatgpt_enterprise_account#token_wo_version IntegrationChatgptEnterpriseAccount#token_wo_version}
	TokenWoVersion *string `field:"optional" json:"tokenWoVersion" yaml:"tokenWoVersion"`
}

