// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aigatewaymodelgroup

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AiGatewayModelGroupConfig struct {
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
	// Name of the model group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_model_group#name AiGatewayModelGroup#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Whether fast mode is allowed for the models and routing rules in the group. Defaults to `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_model_group#allow_fast_mode AiGatewayModelGroup#allow_fast_mode}
	AllowFastMode interface{} `field:"optional" json:"allowFastMode" yaml:"allowFastMode"`
	// RFC 3339 time when the model group stops granting access, such as `2027-01-31T17:00:00Z`, for a time-limited trial.
	//
	// The API stores it in UTC at whole-second precision. It must be in the future when the model group is created; setting a past time on an existing model group expires it immediately. Remove the attribute to make the model group permanent again. Not supported on the default model group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_model_group#expires_at AiGatewayModelGroup#expires_at}
	ExpiresAt *string `field:"optional" json:"expiresAt" yaml:"expiresAt"`
	// Maximum reasoning level permitted for requests that use the group.
	//
	// No group-specific limit applies when unset. Valid values are `none`, `minimal`, `low`, `medium`, `high`, `xhigh`, `max`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_model_group#max_reasoning_level AiGatewayModelGroup#max_reasoning_level}
	MaxReasoningLevel *string `field:"optional" json:"maxReasoningLevel" yaml:"maxReasoningLevel"`
	// IDs of individually selected model catalog entries. Individual selections do not include models added to a provider later.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_model_group#model_ids AiGatewayModelGroup#model_ids}
	ModelIds *[]*float64 `field:"optional" json:"modelIds" yaml:"modelIds"`
	// IDs of selected providers. A provider selection covers the provider's current and future models.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_model_group#provider_ids AiGatewayModelGroup#provider_ids}
	ProviderIds *[]*float64 `field:"optional" json:"providerIds" yaml:"providerIds"`
	// Slugs of selected routing rules, such as `coding-route`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_model_group#routing_rule_slugs AiGatewayModelGroup#routing_rule_slugs}
	RoutingRuleSlugs *[]*string `field:"optional" json:"routingRuleSlugs" yaml:"routingRuleSlugs"`
}

