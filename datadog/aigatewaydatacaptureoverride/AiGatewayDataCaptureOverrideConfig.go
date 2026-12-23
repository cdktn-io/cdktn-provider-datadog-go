// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aigatewaydatacaptureoverride

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AiGatewayDataCaptureOverrideConfig struct {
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
	// Data capture mode for matching requests.
	//
	// `metadata_only` records request metadata without prompt or completion content; `full_capture` also records content. Valid values are `metadata_only`, `full_capture`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_data_capture_override#mode AiGatewayDataCaptureOverride#mode}
	Mode *string `field:"required" json:"mode" yaml:"mode"`
	// Display name of the override. Names need not be unique. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_data_capture_override#name AiGatewayDataCaptureOverride#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Set to `true` to confirm a change that can turn on full capture for more requests, such as creating a `full_capture` override or deleting a `metadata_only` one.
	//
	// The API rejects such a change without it. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_data_capture_override#confirm_full_capture AiGatewayDataCaptureOverride#confirm_full_capture}
	ConfirmFullCapture interface{} `field:"optional" json:"confirmFullCapture" yaml:"confirmFullCapture"`
	// Items that Metadata-only capture adds to matching spans.
	//
	// Some items require others: `tool_output_size`, `tool_names`, and `conversation_shape` require `tool_usage`, and `input_size_by_role` requires `tool_output_size`. When unset, Terraform leaves the current items unchanged. To record no items, use an empty set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_data_capture_override#metadata_capture AiGatewayDataCaptureOverride#metadata_capture}
	MetadataCapture *[]*string `field:"optional" json:"metadataCapture" yaml:"metadataCapture"`
	// Request tags the override matches, such as `provider`, `model`, or `ml_app`.
	//
	// A request matches when it has all of these tags. Keys must be lowercase.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_data_capture_override#tags AiGatewayDataCaptureOverride#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// UUID of a Datadog Team.
	//
	// When set, the override matches requests that select this team with the `x-ai-gateway-team` header. At least one of `team_id`, `user_id`, and `tags` is required.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_data_capture_override#team_id AiGatewayDataCaptureOverride#team_id}
	TeamId *string `field:"optional" json:"teamId" yaml:"teamId"`
	// UUID of a Datadog user. When set, the override matches requests from this user.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_data_capture_override#user_id AiGatewayDataCaptureOverride#user_id}
	UserId *string `field:"optional" json:"userId" yaml:"userId"`
}

