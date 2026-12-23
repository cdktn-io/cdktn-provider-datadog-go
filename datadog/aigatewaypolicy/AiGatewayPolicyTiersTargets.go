// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aigatewaypolicy


type AiGatewayPolicyTiersTargets struct {
	// Model name, or a pattern with a trailing `*`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_policy#model AiGatewayPolicy#model}
	Model *string `field:"required" json:"model" yaml:"model"`
	// Slug of the provider to route to, or `*` to fan out to every provider.
	//
	// When unset, the gateway resolves the provider from the model.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_policy#provider AiGatewayPolicy#provider}
	Provider *string `field:"optional" json:"provider" yaml:"provider"`
}

