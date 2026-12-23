// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventpipeline


type EventPipelineProcessorsVrlProcessor struct {
	// The VRL program to run against each matching event. At most 9997 bytes. Must contain a non-blank character.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#script EventPipeline#script}
	Script *string `field:"required" json:"script" yaml:"script"`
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

