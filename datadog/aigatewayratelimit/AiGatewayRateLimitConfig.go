// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aigatewayratelimit

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AiGatewayRateLimitConfig struct {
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
	// Name of the rate limit.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_rate_limit#name AiGatewayRateLimit#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Whether the rate limit is active. Defaults to `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_rate_limit#enabled AiGatewayRateLimit#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Maximum input tokens per rolling minute. Value must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_rate_limit#input_tokens_per_minute AiGatewayRateLimit#input_tokens_per_minute}
	InputTokensPerMinute *float64 `field:"optional" json:"inputTokensPerMinute" yaml:"inputTokensPerMinute"`
	// Whether the rate limit rejects requests over the limit (`ENFORCE`) or only alerts (`ALERT`).
	//
	// Defaults to the server's default when unset. Valid values are `ALERT`, `ENFORCE`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_rate_limit#mode AiGatewayRateLimit#mode}
	Mode *string `field:"optional" json:"mode" yaml:"mode"`
	// Maximum output tokens per rolling minute. Value must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_rate_limit#output_tokens_per_minute AiGatewayRateLimit#output_tokens_per_minute}
	OutputTokensPerMinute *float64 `field:"optional" json:"outputTokensPerMinute" yaml:"outputTokensPerMinute"`
	// Maximum requests per rolling minute.
	//
	// At least one of `requests_per_minute`, `input_tokens_per_minute`, and `output_tokens_per_minute` is required. Value must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_rate_limit#requests_per_minute AiGatewayRateLimit#requests_per_minute}
	RequestsPerMinute *float64 `field:"optional" json:"requestsPerMinute" yaml:"requestsPerMinute"`
	// Scope tags, such as `provider`, `model`, or `ml_app`.
	//
	// A request counts toward the limit when it has all of these tags. Keys must be lowercase.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_rate_limit#tags AiGatewayRateLimit#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// UUID of a Datadog Team. When set, only requests attributed to this team count toward the limit.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_rate_limit#team_id AiGatewayRateLimit#team_id}
	TeamId *string `field:"optional" json:"teamId" yaml:"teamId"`
	// UUID of a Datadog user. When set, only requests attributed to this user count toward the limit.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_rate_limit#user_id AiGatewayRateLimit#user_id}
	UserId *string `field:"optional" json:"userId" yaml:"userId"`
}

