// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventpipeline


type EventPipelineProcessorsStringBuilderProcessor struct {
	// Name of the attribute that contains the result of the template.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#target EventPipeline#target}
	Target *string `field:"required" json:"target" yaml:"target"`
	// A formula with one or more attributes and raw text. At most 256 characters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#template EventPipeline#template}
	Template *string `field:"required" json:"template" yaml:"template"`
	// Whether the processor is enabled. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#is_enabled EventPipeline#is_enabled}
	IsEnabled interface{} `field:"optional" json:"isEnabled" yaml:"isEnabled"`
	// If `true`, replaces all missing attributes in `template` with an empty string.
	//
	// If `false`, skips the operation when an attribute is missing. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#is_replace_missing EventPipeline#is_replace_missing}
	IsReplaceMissing interface{} `field:"optional" json:"isReplaceMissing" yaml:"isReplaceMissing"`
	// Name of the processor.
	//
	// Omit it for no name; an empty string isn't accepted. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#name EventPipeline#name}
	Name *string `field:"optional" json:"name" yaml:"name"`
}

