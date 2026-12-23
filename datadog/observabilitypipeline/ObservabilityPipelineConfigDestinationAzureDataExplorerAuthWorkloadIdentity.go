// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigDestinationAzureDataExplorerAuthWorkloadIdentity struct {
	// The client ID of the Microsoft Entra application. If omitted, it is read from the environment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#client_id ObservabilityPipeline#client_id}
	ClientId *string `field:"optional" json:"clientId" yaml:"clientId"`
	// The Microsoft Entra tenant ID. If omitted, it is read from the environment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#tenant_id ObservabilityPipeline#tenant_id}
	TenantId *string `field:"optional" json:"tenantId" yaml:"tenantId"`
	// Path to the federated token file. If omitted, it is read from the environment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#token_file_path ObservabilityPipeline#token_file_path}
	TokenFilePath *string `field:"optional" json:"tokenFilePath" yaml:"tokenFilePath"`
}

