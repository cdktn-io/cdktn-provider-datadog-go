// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventpipeline


type EventPipelineProcessorsAggregationKeyProcessor struct {
	// Event attributes and tags whose values are hashed into the aggregation key.
	//
	// Prefix a value with `@` to use an event attribute (for example `@check.name`); any other value is a tag key (for example `host`). Between 1 and 5 sources.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#sources EventPipeline#sources}
	Sources *[]*string `field:"required" json:"sources" yaml:"sources"`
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
	// Whether to replace an aggregation key the event already has.
	//
	// If `false`, events that already have an aggregation key are left unchanged. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#overwrite_existing EventPipeline#overwrite_existing}
	OverwriteExisting interface{} `field:"optional" json:"overwriteExisting" yaml:"overwriteExisting"`
}

