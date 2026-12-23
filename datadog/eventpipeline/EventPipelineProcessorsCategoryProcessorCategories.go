// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventpipeline


type EventPipelineProcessorsCategoryProcessorCategories struct {
	// Filter that selects the events that belong to the category.
	//
	// Omit it for no filter; the API stores an omitted filter as an empty query.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#filter EventPipeline#filter}
	Filter *EventPipelineProcessorsCategoryProcessorCategoriesFilter `field:"optional" json:"filter" yaml:"filter"`
	// Value to assign to the target attribute when the category filter matches.
	//
	// Omit it for no value; an empty string isn't accepted. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#name EventPipeline#name}
	Name *string `field:"optional" json:"name" yaml:"name"`
}

