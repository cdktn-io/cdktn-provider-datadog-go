// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package rumretentionfilter


type RumRetentionFilterCrossProductSampling struct {
	// Whether the cross-product retention filter for APM traces is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/rum_retention_filter#trace_enabled RumRetentionFilter#trace_enabled}
	TraceEnabled interface{} `field:"optional" json:"traceEnabled" yaml:"traceEnabled"`
	// The percentage of retained sessions with ingested traces whose traces are indexed.
	//
	// Supports up to two decimal places. Value must be between 0.000000 and 100.000000.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/rum_retention_filter#trace_sample_rate RumRetentionFilter#trace_sample_rate}
	TraceSampleRate *float64 `field:"optional" json:"traceSampleRate" yaml:"traceSampleRate"`
}

