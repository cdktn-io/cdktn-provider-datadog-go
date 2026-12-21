// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigDestinationAzureDataExplorerAuthClientSecret struct {
	// The Microsoft Entra application (client) ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#azure_client_id ObservabilityPipeline#azure_client_id}
	AzureClientId *string `field:"required" json:"azureClientId" yaml:"azureClientId"`
	// Name of the environment variable or secret that holds the Microsoft Entra application client secret.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#azure_client_secret_key ObservabilityPipeline#azure_client_secret_key}
	AzureClientSecretKey *string `field:"required" json:"azureClientSecretKey" yaml:"azureClientSecretKey"`
	// The Microsoft Entra tenant ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/observability_pipeline#azure_tenant_id ObservabilityPipeline#azure_tenant_id}
	AzureTenantId *string `field:"required" json:"azureTenantId" yaml:"azureTenantId"`
}

