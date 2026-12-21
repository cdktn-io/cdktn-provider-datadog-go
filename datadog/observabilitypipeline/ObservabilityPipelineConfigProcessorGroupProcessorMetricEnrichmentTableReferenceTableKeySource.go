// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigProcessorGroupProcessorMetricEnrichmentTableReferenceTableKeySource struct {
	// The lookup source type.
	//
	// Use `metric_name` to look up the metric name, or `tag` to look up the value of the metric tag set in `name`. Valid values are `metric_name`, `tag`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#type ObservabilityPipeline#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The Datadog tag key used as the lookup key. Required when `type` is `tag`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#name ObservabilityPipeline#name}
	Name *string `field:"optional" json:"name" yaml:"name"`
}

