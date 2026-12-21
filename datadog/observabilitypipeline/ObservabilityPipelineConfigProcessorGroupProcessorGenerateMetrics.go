// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigProcessorGroupProcessorGenerateMetrics struct {
	// [Recommended] Indicates whether generated metrics are automatically aggregated and enriched with the `worker_uuid` tag before being sent to the metric destination.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#enabled_metric_aggregation ObservabilityPipeline#enabled_metric_aggregation}
	EnabledMetricAggregation interface{} `field:"optional" json:"enabledMetricAggregation" yaml:"enabledMetricAggregation"`
	// metric block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#metric ObservabilityPipeline#metric}
	Metric interface{} `field:"optional" json:"metric" yaml:"metric"`
}

