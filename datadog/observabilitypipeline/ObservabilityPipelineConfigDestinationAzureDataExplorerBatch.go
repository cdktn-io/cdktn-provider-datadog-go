// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigDestinationAzureDataExplorerBatch struct {
	// Maximum batch size in bytes. Value must be between 1 and 4000000.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#max_bytes ObservabilityPipeline#max_bytes}
	MaxBytes *float64 `field:"optional" json:"maxBytes" yaml:"maxBytes"`
	// Maximum number of events per batch before it is flushed. Value must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#max_events ObservabilityPipeline#max_events}
	MaxEvents *float64 `field:"optional" json:"maxEvents" yaml:"maxEvents"`
	// Maximum number of seconds to wait before flushing a partial batch. Value must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#timeout_secs ObservabilityPipeline#timeout_secs}
	TimeoutSecs *float64 `field:"optional" json:"timeoutSecs" yaml:"timeoutSecs"`
}

