// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventpipeline


type EventPipelineProcessorsCategoryProcessor struct {
	// List of categories, each with a filter and the value to assign to events that match it.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#categories EventPipeline#categories}
	Categories interface{} `field:"required" json:"categories" yaml:"categories"`
	// Name of the target attribute whose value is defined by the matching category.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#target EventPipeline#target}
	Target *string `field:"required" json:"target" yaml:"target"`
	// Whether the processor is enabled. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#is_enabled EventPipeline#is_enabled}
	IsEnabled interface{} `field:"optional" json:"isEnabled" yaml:"isEnabled"`
	// Name of the processor.
	//
	// Omit it for no name; an empty string isn't accepted. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#name EventPipeline#name}
	Name *string `field:"optional" json:"name" yaml:"name"`
}

