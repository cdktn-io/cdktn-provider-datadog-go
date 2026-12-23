// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aigatewayroutingrule


type AiGatewayRoutingRuleTiersTargets struct {
	// Marks the default target of a `classified` tier, which receives requests that don't match any rubric.
	//
	// Each `classified` tier must have exactly one default target.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_routing_rule#default AiGatewayRoutingRule#default}
	Default interface{} `field:"optional" json:"default" yaml:"default"`
	// Model to route to. Required for a model target.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_routing_rule#model AiGatewayRoutingRule#model}
	Model *string `field:"optional" json:"model" yaml:"model"`
	// Slug of the provider to route to, or `*` to route to any provider that serves the model.
	//
	// Required for a model target.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_routing_rule#provider AiGatewayRoutingRule#provider}
	Provider *string `field:"optional" json:"provider" yaml:"provider"`
	// Reasoning effort override for a model target.
	//
	// When unset, the caller's and provider's defaults apply. Valid values are `none`, `minimal`, `low`, `medium`, `high`, `xhigh`, `max`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_routing_rule#reasoning_level AiGatewayRoutingRule#reasoning_level}
	ReasoningLevel *string `field:"optional" json:"reasoningLevel" yaml:"reasoningLevel"`
	// Slug of another routing rule to route to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_routing_rule#routing_rule AiGatewayRoutingRule#routing_rule}
	RoutingRule *string `field:"optional" json:"routingRule" yaml:"routingRule"`
	// Description of when the decision model should pick this target, up to 300 characters.
	//
	// Required on every target of a `classified` tier except the default one, and not allowed in other tiers.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_routing_rule#rubric AiGatewayRoutingRule#rubric}
	Rubric *string `field:"optional" json:"rubric" yaml:"rubric"`
	// Relative weight of the target in a `weighted_affinity` tier.
	//
	// The API uses 1 when it's unset. Not allowed in other tiers. Value must be between 1 and 10000.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_routing_rule#weight AiGatewayRoutingRule#weight}
	Weight *float64 `field:"optional" json:"weight" yaml:"weight"`
}

