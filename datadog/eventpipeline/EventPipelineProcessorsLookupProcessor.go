// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventpipeline


type EventPipelineProcessorsLookupProcessor struct {
	// Mapping table of source values and their associated target values, formatted as `["source_key1,target_value1", "source_key2,target_value2"]`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#lookup_table EventPipeline#lookup_table}
	LookupTable *[]*string `field:"required" json:"lookupTable" yaml:"lookupTable"`
	// Source attribute used to perform the lookup.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#source EventPipeline#source}
	Source *string `field:"required" json:"source" yaml:"source"`
	// Name of the attribute that contains the corresponding value in the mapping table, or `default_lookup` if the value is not found.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#target EventPipeline#target}
	Target *string `field:"required" json:"target" yaml:"target"`
	// Value to set the target attribute to if the source value is not found in the mapping table.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#default_lookup EventPipeline#default_lookup}
	DefaultLookup *string `field:"optional" json:"defaultLookup" yaml:"defaultLookup"`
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

