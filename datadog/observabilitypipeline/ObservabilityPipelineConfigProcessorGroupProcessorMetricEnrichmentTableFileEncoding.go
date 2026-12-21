// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigProcessorGroupProcessorMetricEnrichmentTableFileEncoding struct {
	// The single character that separates columns in the file.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#delimiter ObservabilityPipeline#delimiter}
	Delimiter *string `field:"required" json:"delimiter" yaml:"delimiter"`
	// Whether the first row of the file contains column headers.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#includes_headers ObservabilityPipeline#includes_headers}
	IncludesHeaders interface{} `field:"required" json:"includesHeaders" yaml:"includesHeaders"`
	// The encoding format of the file. The value should always be `csv`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#type ObservabilityPipeline#type}
	Type *string `field:"required" json:"type" yaml:"type"`
}

