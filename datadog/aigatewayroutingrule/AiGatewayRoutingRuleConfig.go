// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aigatewayroutingrule

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AiGatewayRoutingRuleConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// Organization-unique slug of the routing rule, in lowercase kebab case. Changing it replaces the routing rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_routing_rule#slug AiGatewayRoutingRule#slug}
	Slug *string `field:"required" json:"slug" yaml:"slug"`
	// Ordered fallback tiers. The gateway routes to a destination in the first tier and falls back to later tiers.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_routing_rule#tiers AiGatewayRoutingRule#tiers}
	Tiers interface{} `field:"required" json:"tiers" yaml:"tiers"`
}

