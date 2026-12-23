// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaiusageandcostsaccount


type IntegrationOpenaiUsageAndCostsAccountAuthenticationOpenAiUsageAndCostsIntegrationAccountBearerTokenAuth struct {
	// The authentication method type. Valid values are `bearer_token`. Defaults to `"bearer_token"`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_usage_and_costs_account#auth_type IntegrationOpenaiUsageAndCostsAccount#auth_type}
	AuthType *string `field:"optional" json:"authType" yaml:"authType"`
	// An admin-scoped OpenAI API key.
	//
	// Create it on the [Admin keys page](https://platform.openai.com/settings/organization/admin-keys) of your OpenAI organization settings. Project-scoped and standard keys cannot read organization usage or costs. Admin keys cannot call model endpoints; to run evaluations in LLM Observability, use the OpenAI Model Inference integration. Exactly one of `token` or `token_wo` must be set. Prefer `token_wo`, which Terraform 1.11+ keeps out of state; this attribute is stored in Terraform state.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_usage_and_costs_account#token IntegrationOpenaiUsageAndCostsAccount#token}
	Token *string `field:"optional" json:"token" yaml:"token"`
	// An admin-scoped OpenAI API key.
	//
	// Create it on the [Admin keys page](https://platform.openai.com/settings/organization/admin-keys) of your OpenAI organization settings. Project-scoped and standard keys cannot read organization usage or costs. Admin keys cannot call model endpoints; to run evaluations in LLM Observability, use the OpenAI Model Inference integration. This write-only value is not stored in Terraform state. Requires Terraform 1.11+.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_usage_and_costs_account#token_wo IntegrationOpenaiUsageAndCostsAccount#token_wo}
	TokenWo *string `field:"optional" json:"tokenWo" yaml:"tokenWo"`
	// Version trigger for token_wo rotation. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_usage_and_costs_account#token_wo_version IntegrationOpenaiUsageAndCostsAccount#token_wo_version}
	TokenWoVersion *string `field:"optional" json:"tokenWoVersion" yaml:"tokenWoVersion"`
}

