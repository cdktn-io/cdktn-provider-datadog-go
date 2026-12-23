// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventpipeline


type EventPipelineProcessorsCategoryProcessorCategoriesFilter struct {
	// The event search query that selects the events that belong to the category.
	//
	// An empty query isn't accepted; omit `filter` instead.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/event_pipeline#query EventPipeline#query}
	Query *string `field:"required" json:"query" yaml:"query"`
}

