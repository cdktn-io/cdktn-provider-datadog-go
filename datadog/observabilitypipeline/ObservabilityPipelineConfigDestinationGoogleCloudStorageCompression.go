// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigDestinationGoogleCloudStorageCompression struct {
	// Compression algorithm. One of `gzip` or `zstd`. Valid values are `gzip`, `zstd`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#algorithm ObservabilityPipeline#algorithm}
	Algorithm *string `field:"required" json:"algorithm" yaml:"algorithm"`
	// Compression level. Applies to `gzip` (1-9) and `zstd` (1-21).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#level ObservabilityPipeline#level}
	Level *float64 `field:"required" json:"level" yaml:"level"`
}

