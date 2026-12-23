// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aigatewayroutingrule


type AiGatewayRoutingRuleTiers struct {
	// Destinations in the tier, in order.
	//
	// A target is either a model, set with `provider` and `model`, or another routing rule, set with `routing_rule`. A routing rule target must be the only target in its tier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_routing_rule#targets AiGatewayRoutingRule#targets}
	Targets interface{} `field:"required" json:"targets" yaml:"targets"`
	// Decision model of a `classified` tier. Required on a `classified` tier and not allowed on others.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_routing_rule#classifier AiGatewayRoutingRule#classifier}
	Classifier *AiGatewayRoutingRuleTiersClassifier `field:"optional" json:"classifier" yaml:"classifier"`
	// How the tier orders its targets.
	//
	// `configured` tries them in the order listed. `weighted_affinity` spreads requests by each target's `weight`. `classified`, which lets a decision model pick one target by its `rubric`, is allowed only on the first tier. Valid values are `configured`, `weighted_affinity`, `classified`. Defaults to `"configured"`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_routing_rule#ordering AiGatewayRoutingRule#ordering}
	Ordering *string `field:"optional" json:"ordering" yaml:"ordering"`
}

