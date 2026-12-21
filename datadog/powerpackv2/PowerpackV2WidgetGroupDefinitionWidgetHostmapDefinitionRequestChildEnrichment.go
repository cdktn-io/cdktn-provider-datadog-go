// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package powerpackv2


type PowerpackV2WidgetGroupDefinitionWidgetHostmapDefinitionRequestChildEnrichment struct {
	// formula block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/powerpack_v2#formula PowerpackV2#formula}
	Formula interface{} `field:"required" json:"formula" yaml:"formula"`
	// query block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/powerpack_v2#query PowerpackV2#query}
	Query interface{} `field:"required" json:"query" yaml:"query"`
	// Response format for the scalar formula request. Valid values are `scalar`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/powerpack_v2#response_format PowerpackV2#response_format}
	ResponseFormat *string `field:"required" json:"responseFormat" yaml:"responseFormat"`
}

