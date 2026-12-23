// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventpipeline


type EventPipelineProcessors struct {
	// Aggregation key processor, which computes the event aggregation key from the values of event attributes and tags.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#aggregation_key_processor EventPipeline#aggregation_key_processor}
	AggregationKeyProcessor *EventPipelineProcessorsAggregationKeyProcessor `field:"optional" json:"aggregationKeyProcessor" yaml:"aggregationKeyProcessor"`
	// Arithmetic processor, which stores the result of a formula over event attributes in a target attribute.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#arithmetic_processor EventPipeline#arithmetic_processor}
	ArithmeticProcessor *EventPipelineProcessorsArithmeticProcessor `field:"optional" json:"arithmeticProcessor" yaml:"arithmeticProcessor"`
	// Attribute remapper, which remaps one or more source attributes or tags to a target attribute or tag.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#attribute_remapper EventPipeline#attribute_remapper}
	AttributeRemapper *EventPipelineProcessorsAttributeRemapper `field:"optional" json:"attributeRemapper" yaml:"attributeRemapper"`
	// Category processor, which assigns a value to the target attribute based on the first category whose filter matches the event.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#category_processor EventPipeline#category_processor}
	CategoryProcessor *EventPipelineProcessorsCategoryProcessor `field:"optional" json:"categoryProcessor" yaml:"categoryProcessor"`
	// Date remapper, which defines the event timestamp from one of the source attributes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#date_remapper EventPipeline#date_remapper}
	DateRemapper *EventPipelineProcessorsDateRemapper `field:"optional" json:"dateRemapper" yaml:"dateRemapper"`
	// Grok parser, which extracts attributes from a semi-structured text attribute using grok rules.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#grok_parser EventPipeline#grok_parser}
	GrokParser *EventPipelineProcessorsGrokParser `field:"optional" json:"grokParser" yaml:"grokParser"`
	// Lookup processor, which maps the value of a source attribute to a target attribute using a static mapping table.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#lookup_processor EventPipeline#lookup_processor}
	LookupProcessor *EventPipelineProcessorsLookupProcessor `field:"optional" json:"lookupProcessor" yaml:"lookupProcessor"`
	// Reference table lookup processor, which maps the value of a source attribute to a target attribute using a Reference Table.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#reference_table_lookup_processor EventPipeline#reference_table_lookup_processor}
	ReferenceTableLookupProcessor *EventPipelineProcessorsReferenceTableLookupProcessor `field:"optional" json:"referenceTableLookupProcessor" yaml:"referenceTableLookupProcessor"`
	// Service remapper, which defines the event service from one of the source attributes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#service_remapper EventPipeline#service_remapper}
	ServiceRemapper *EventPipelineProcessorsServiceRemapper `field:"optional" json:"serviceRemapper" yaml:"serviceRemapper"`
	// Status remapper, which defines the event status from one of the source attributes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#status_remapper EventPipeline#status_remapper}
	StatusRemapper *EventPipelineProcessorsStatusRemapper `field:"optional" json:"statusRemapper" yaml:"statusRemapper"`
	// String builder processor, which stores the result of a template over event attributes and raw text in a target attribute.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#string_builder_processor EventPipeline#string_builder_processor}
	StringBuilderProcessor *EventPipelineProcessorsStringBuilderProcessor `field:"optional" json:"stringBuilderProcessor" yaml:"stringBuilderProcessor"`
	// VRL processor, which transforms events with a [Vector Remap Language (VRL)](https://vector.dev/docs/reference/vrl/) program. Available only to organizations that have it enabled; for other organizations, the API rejects pipelines that contain it. The script is compiled when the pipeline is saved, and the API rejects scripts that don't compile or that write to or delete reserved event fields.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#vrl_processor EventPipeline#vrl_processor}
	VrlProcessor *EventPipelineProcessorsVrlProcessor `field:"optional" json:"vrlProcessor" yaml:"vrlProcessor"`
}

