// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigDestinationAzureDataExplorerAuth struct {
	// azure_cli block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#azure_cli ObservabilityPipeline#azure_cli}
	AzureCli interface{} `field:"optional" json:"azureCli" yaml:"azureCli"`
	// client_certificate block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#client_certificate ObservabilityPipeline#client_certificate}
	ClientCertificate interface{} `field:"optional" json:"clientCertificate" yaml:"clientCertificate"`
	// client_secret block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#client_secret ObservabilityPipeline#client_secret}
	ClientSecret interface{} `field:"optional" json:"clientSecret" yaml:"clientSecret"`
	// managed_identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#managed_identity ObservabilityPipeline#managed_identity}
	ManagedIdentity interface{} `field:"optional" json:"managedIdentity" yaml:"managedIdentity"`
	// managed_identity_client_assertion block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#managed_identity_client_assertion ObservabilityPipeline#managed_identity_client_assertion}
	ManagedIdentityClientAssertion interface{} `field:"optional" json:"managedIdentityClientAssertion" yaml:"managedIdentityClientAssertion"`
	// workload_identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#workload_identity ObservabilityPipeline#workload_identity}
	WorkloadIdentity interface{} `field:"optional" json:"workloadIdentity" yaml:"workloadIdentity"`
}

