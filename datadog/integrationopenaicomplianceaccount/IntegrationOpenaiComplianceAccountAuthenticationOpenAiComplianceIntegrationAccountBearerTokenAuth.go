// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaicomplianceaccount


type IntegrationOpenaiComplianceAccountAuthenticationOpenAiComplianceIntegrationAccountBearerTokenAuth struct {
	// The authentication method type. Valid values are `bearer_token`. Defaults to `"bearer_token"`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#auth_type IntegrationOpenaiComplianceAccount#auth_type}
	AuthType *string `field:"optional" json:"authType" yaml:"authType"`
	// Admin key for the ChatGPT workspace, created in the [OpenAI Admin Console](https://admin.openai.com) under **Credentials > Admin keys**. Grant the read permission for each log type you enable. When the key expires, collection stops until you update `token`. Exactly one of `token` or `token_wo` must be set. Prefer `token_wo`, which Terraform 1.11+ keeps out of state; this attribute is stored in Terraform state.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#token IntegrationOpenaiComplianceAccount#token}
	Token *string `field:"optional" json:"token" yaml:"token"`
	// Admin key for the ChatGPT workspace, created in the [OpenAI Admin Console](https://admin.openai.com) under **Credentials > Admin keys**. Grant the read permission for each log type you enable. When the key expires, collection stops until you update `token`. This write-only value is not stored in Terraform state. Requires Terraform 1.11+.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#token_wo IntegrationOpenaiComplianceAccount#token_wo}
	TokenWo *string `field:"optional" json:"tokenWo" yaml:"tokenWo"`
	// Version trigger for token_wo rotation. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#token_wo_version IntegrationOpenaiComplianceAccount#token_wo_version}
	TokenWoVersion *string `field:"optional" json:"tokenWoVersion" yaml:"tokenWoVersion"`
}

