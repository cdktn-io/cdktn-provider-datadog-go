// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigProcessorGroupProcessorMetricEnrichmentTable struct {
	// file block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#file ObservabilityPipeline#file}
	File interface{} `field:"optional" json:"file" yaml:"file"`
	// reference_table block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#reference_table ObservabilityPipeline#reference_table}
	ReferenceTable interface{} `field:"optional" json:"referenceTable" yaml:"referenceTable"`
}

