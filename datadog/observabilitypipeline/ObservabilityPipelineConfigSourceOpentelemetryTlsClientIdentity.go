// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigSourceOpentelemetryTlsClientIdentity struct {
	// allowlist block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#allowlist ObservabilityPipeline#allowlist}
	Allowlist interface{} `field:"optional" json:"allowlist" yaml:"allowlist"`
	// Path to an allowlist file, relative to the `config` subdirectory of the Worker's data directory.
	//
	// The Worker reloads the file when it changes. Must not contain parent directory (`..`) references. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#allowlist_file ObservabilityPipeline#allowlist_file}
	AllowlistFile *string `field:"optional" json:"allowlistFile" yaml:"allowlistFile"`
	// What happens to a client that no rule allows.
	//
	// `enforce` rejects the TLS handshake. `audit` accepts the client and reports that it would have been rejected. Valid values are `enforce`, `audit`. Defaults to `"enforce"`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#mode ObservabilityPipeline#mode}
	Mode *string `field:"optional" json:"mode" yaml:"mode"`
}

