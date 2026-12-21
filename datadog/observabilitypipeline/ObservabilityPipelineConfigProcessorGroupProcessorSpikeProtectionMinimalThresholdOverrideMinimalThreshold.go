// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigProcessorGroupProcessorSpikeProtectionMinimalThresholdOverrideMinimalThreshold struct {
	// The minimal threshold type.
	//
	// One of `threshold`, `always_keep`. `always_keep` exempts the matching partition from spike protection. Valid values are `threshold`, `always_keep`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#type ObservabilityPipeline#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The minimum volume, in bytes, that must be observed within 24 hours before spike protection can activate for the matching partition.
	//
	// Used only when `type` is `threshold`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#bytes ObservabilityPipeline#bytes}
	Bytes *float64 `field:"optional" json:"bytes" yaml:"bytes"`
}

