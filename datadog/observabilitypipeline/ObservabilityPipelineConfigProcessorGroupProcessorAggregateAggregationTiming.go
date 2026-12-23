// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigProcessorGroupProcessorAggregateAggregationTiming struct {
	// Determines whether metrics are assigned to aggregation windows based on when they are processed (`system_time`) or their timestamps (`event_time`).
	//
	// Valid values are `system_time`, `event_time`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#type ObservabilityPipeline#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// Grace period, in seconds, for late-arriving metrics when using event time.
	//
	// Defaults to 10 seconds when omitted. Value must be between 0 and 3600.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#allowed_lateness_secs ObservabilityPipeline#allowed_lateness_secs}
	AllowedLatenessSecs *float64 `field:"optional" json:"allowedLatenessSecs" yaml:"allowedLatenessSecs"`
}

