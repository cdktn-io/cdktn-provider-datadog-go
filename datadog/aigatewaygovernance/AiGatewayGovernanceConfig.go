// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aigatewaygovernance

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AiGatewayGovernanceConfig struct {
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
	// Default data capture mode, used for requests that don't match a data capture override.
	//
	// `metadata_only` records request metadata without prompt or completion content. `full_capture` also records prompt and completion content. Valid values are `metadata_only`, `full_capture`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_governance#data_capture_mode AiGatewayGovernance#data_capture_mode}
	DataCaptureMode *string `field:"required" json:"dataCaptureMode" yaml:"dataCaptureMode"`
	// Items that Metadata-only capture adds to spans.
	//
	// Some items require others: `tool_output_size`, `tool_names`, and `conversation_shape` require `tool_usage`, and `input_size_by_role` requires `tool_output_size`. When unset, Terraform leaves the current items unchanged. To record no items, set this attribute to an empty set (`[]`).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_governance#metadata_capture AiGatewayGovernance#metadata_capture}
	MetadataCapture *[]*string `field:"optional" json:"metadataCapture" yaml:"metadataCapture"`
	// Whether every request must reach a provider covered by a zero data retention agreement (`required`) or not (`off`).
	//
	// When unset, Terraform leaves the current requirement unchanged. Valid values are `off`, `required`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/ai_gateway_governance#zdr_mode AiGatewayGovernance#zdr_mode}
	ZdrMode *string `field:"optional" json:"zdrMode" yaml:"zdrMode"`
}

