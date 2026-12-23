// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationanthropicusageandcostsaccount


type IntegrationAnthropicUsageAndCostsAccountAuthenticationAnthropicUsageAndCostsIntegrationAccountBearerTokenAuth struct {
	// The authentication method type. Valid values are `bearer_token`. Defaults to `"bearer_token"`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_anthropic_usage_and_costs_account#auth_type IntegrationAnthropicUsageAndCostsAccount#auth_type}
	AuthType *string `field:"optional" json:"authType" yaml:"authType"`
	// Anthropic Admin API key with permission to read usage and cost data, or an Analytics API key with the `read:analytics` scope.
	//
	// Generate an Admin API key in the Anthropic Console under **Settings > Admin Keys**. Exactly one of `token` or `token_wo` must be set. Prefer `token_wo`, which Terraform 1.11+ keeps out of state; this attribute is stored in Terraform state.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_anthropic_usage_and_costs_account#token IntegrationAnthropicUsageAndCostsAccount#token}
	Token *string `field:"optional" json:"token" yaml:"token"`
	// Anthropic Admin API key with permission to read usage and cost data, or an Analytics API key with the `read:analytics` scope.
	//
	// Generate an Admin API key in the Anthropic Console under **Settings > Admin Keys**. This write-only value is not stored in Terraform state. Requires Terraform 1.11+.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_anthropic_usage_and_costs_account#token_wo IntegrationAnthropicUsageAndCostsAccount#token_wo}
	TokenWo *string `field:"optional" json:"tokenWo" yaml:"tokenWo"`
	// Version trigger for token_wo rotation. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_anthropic_usage_and_costs_account#token_wo_version IntegrationAnthropicUsageAndCostsAccount#token_wo_version}
	TokenWoVersion *string `field:"optional" json:"tokenWoVersion" yaml:"tokenWoVersion"`
}

