// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigA struct {
	// anomaly_detection block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#anomaly_detection ObservabilityPipeline#anomaly_detection}
	AnomalyDetection interface{} `field:"optional" json:"anomalyDetection" yaml:"anomalyDetection"`
	// destination block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#destination ObservabilityPipeline#destination}
	Destination interface{} `field:"optional" json:"destination" yaml:"destination"`
	// The type of data being ingested. Defaults to `logs` if not specified. Valid values are `logs`, `metrics`, `traces`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#pipeline_type ObservabilityPipeline#pipeline_type}
	PipelineType *string `field:"optional" json:"pipelineType" yaml:"pipelineType"`
	// processor_group block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#processor_group ObservabilityPipeline#processor_group}
	ProcessorGroup interface{} `field:"optional" json:"processorGroup" yaml:"processorGroup"`
	// source block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#source ObservabilityPipeline#source}
	Source interface{} `field:"optional" json:"source" yaml:"source"`
	// Optional base64-encoded metadata used for UI rendering.
	//
	// Treat this value as opaque and do not edit it manually. Metadata returned by the API is preserved in state and sent unchanged during subsequent updates when this attribute is not configured.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#ui_metadata ObservabilityPipeline#ui_metadata}
	UiMetadata *string `field:"optional" json:"uiMetadata" yaml:"uiMetadata"`
	// Set to `true` to continue using the legacy search syntax while migrating filter queries.
	//
	// After migrating all queries to the new syntax, set to `false`. The legacy syntax is deprecated and will eventually be removed. Requires Observability Pipelines Worker 2.11 or later. Only applies to `logs` pipelines. This field is ignored for `metrics` pipelines. See https://docs.datadoghq.com/observability_pipelines/guide/upgrade_your_filter_queries_to_the_new_search_syntax/ for more information.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#use_legacy_search_syntax ObservabilityPipeline#use_legacy_search_syntax}
	UseLegacySearchSyntax interface{} `field:"optional" json:"useLegacySearchSyntax" yaml:"useLegacySearchSyntax"`
}

