// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigProcessorGroupProcessorSpikeProtection struct {
	// Name of the spike protection rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#name ObservabilityPipeline#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The action to take when a spike is detected.
	//
	// One of `drop`, `no_action`, `overflow_routing`. When `overflow_routing` is used, there must be a destination whose `inputs` reference this processor with the `<processor-id>.overflow_events` suffix to route the overflowing events. Valid values are `drop`, `no_action`, `overflow_routing`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#spike_action ObservabilityPipeline#spike_action}
	SpikeAction *string `field:"required" json:"spikeAction" yaml:"spikeAction"`
	// The action to take when an event is missing one of the `partition_fields`.
	//
	// One of `ignore`, `default_bucket`. Valid values are `ignore`, `default_bucket`. Defaults to `"ignore"`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#action_when_missing_partitions ObservabilityPipeline#action_when_missing_partitions}
	ActionWhenMissingPartitions *string `field:"optional" json:"actionWhenMissingPartitions" yaml:"actionWhenMissingPartitions"`
	// The minimum volume, in bytes, that must be observed within 24 hours before spike protection can activate.
	//
	// Defaults to 100 GiB.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#minimal_threshold ObservabilityPipeline#minimal_threshold}
	MinimalThreshold *float64 `field:"optional" json:"minimalThreshold" yaml:"minimalThreshold"`
	// minimal_threshold_override block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#minimal_threshold_override ObservabilityPipeline#minimal_threshold_override}
	MinimalThresholdOverride interface{} `field:"optional" json:"minimalThresholdOverride" yaml:"minimalThresholdOverride"`
	// A list of fields used to segment log traffic.
	//
	// Volume is learned and evaluated independently for each unique combination of these field values. A maximum of five fields is supported.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#partition_fields ObservabilityPipeline#partition_fields}
	PartitionFields *[]*string `field:"optional" json:"partitionFields" yaml:"partitionFields"`
	// The number of standard deviations above the learned mean volume that must be exceeded before a spike is detected.
	//
	// Defaults to `5`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#spike_threshold ObservabilityPipeline#spike_threshold}
	SpikeThreshold *float64 `field:"optional" json:"spikeThreshold" yaml:"spikeThreshold"`
}

