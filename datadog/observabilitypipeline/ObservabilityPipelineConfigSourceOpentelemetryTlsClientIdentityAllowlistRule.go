// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigSourceOpentelemetryTlsClientIdentityAllowlistRule struct {
	// Unique rule name, reported in metrics. Must contain only letters, digits, `.`, `_`, or `-`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#name ObservabilityPipeline#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Patterns for the certificate subject common name. Matching is case-sensitive, and `*` matches any characters, including dots.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#common_names ObservabilityPipeline#common_names}
	CommonNames *[]*string `field:"optional" json:"commonNames" yaml:"commonNames"`
	// Patterns for DNS subject alternative names. Matching is case-insensitive, and `*` matches any characters within one DNS label.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#dns_sans ObservabilityPipeline#dns_sans}
	DnsSans *[]*string `field:"optional" json:"dnsSans" yaml:"dnsSans"`
	// Patterns for URI subject alternative names.
	//
	// Matching is case-sensitive. `*` matches any characters within one path segment, and a trailing `/**` matches the path and everything below it. Wildcards are only supported in the path.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#uri_sans ObservabilityPipeline#uri_sans}
	UriSans *[]*string `field:"optional" json:"uriSans" yaml:"uriSans"`
}

