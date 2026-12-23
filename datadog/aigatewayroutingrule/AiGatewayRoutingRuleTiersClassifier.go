// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aigatewayroutingrule


type AiGatewayRoutingRuleTiersClassifier struct {
	// Canonical name of the decision model on that provider.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_routing_rule#model AiGatewayRoutingRule#model}
	Model *string `field:"required" json:"model" yaml:"model"`
	// Slug of the provider that serves the decision model. It must be an OpenAI, Baseten, or TypeSafe provider.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_routing_rule#provider AiGatewayRoutingRule#provider}
	Provider *string `field:"required" json:"provider" yaml:"provider"`
	// Minimum confidence that the picked target must reach.
	//
	// If the confidence is lower, the request goes to the default target. Value must be between 0.000000 and 1.000000. Defaults to `0.5`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_routing_rule#confidence_threshold AiGatewayRoutingRule#confidence_threshold}
	ConfidenceThreshold *float64 `field:"optional" json:"confidenceThreshold" yaml:"confidenceThreshold"`
	// Prompt that tells the decision model about the rule's traffic, up to 2000 characters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_routing_rule#context AiGatewayRoutingRule#context}
	Context *string `field:"optional" json:"context" yaml:"context"`
}

