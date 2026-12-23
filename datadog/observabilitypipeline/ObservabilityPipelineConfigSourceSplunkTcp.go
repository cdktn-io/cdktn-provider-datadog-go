// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigSourceSplunkTcp struct {
	// Name of the environment variable or secret that holds the listen address for the Splunk TCP receiver.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#address_key ObservabilityPipeline#address_key}
	AddressKey *string `field:"optional" json:"addressKey" yaml:"addressKey"`
	// Maximum duration, in seconds, that a connection can remain open before it is closed.
	//
	// When unset, connections can remain open indefinitely.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#max_connection_duration_secs ObservabilityPipeline#max_connection_duration_secs}
	MaxConnectionDurationSecs *float64 `field:"optional" json:"maxConnectionDurationSecs" yaml:"maxConnectionDurationSecs"`
	// tls block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#tls ObservabilityPipeline#tls}
	Tls interface{} `field:"optional" json:"tls" yaml:"tls"`
}

