// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aigatewaypolicy

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AiGatewayPolicyConfig struct {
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
	// Inbound request pattern the policy applies to, such as `coding-agent` or `gpt-5*`.
	//
	// It must not contain whitespace, and `*` is allowed only as a trailing wildcard. Changing it replaces the policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_policy#inbound AiGatewayPolicy#inbound}
	Inbound *string `field:"required" json:"inbound" yaml:"inbound"`
	// Ordered fallback tiers. The gateway routes to a target in the first tier and falls back to later tiers.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_policy#tiers AiGatewayPolicy#tiers}
	Tiers interface{} `field:"required" json:"tiers" yaml:"tiers"`
	// Routing priority of the policy. Defaults to `0`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_policy#priority AiGatewayPolicy#priority}
	Priority *float64 `field:"optional" json:"priority" yaml:"priority"`
	// UUID of a Datadog user.
	//
	// When set, the policy applies only to that user's requests; otherwise it applies to the whole organization. Changing it replaces the policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_policy#user_id AiGatewayPolicy#user_id}
	UserId *string `field:"optional" json:"userId" yaml:"userId"`
}

