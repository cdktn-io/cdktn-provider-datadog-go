// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigProcessorGroupProcessorMetricEnrichmentTableFileKey struct {
	// The CSV column name or index to match against the lookup value.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#column ObservabilityPipeline#column}
	Column *string `field:"required" json:"column" yaml:"column"`
	// source block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#source ObservabilityPipeline#source}
	Source interface{} `field:"optional" json:"source" yaml:"source"`
}

