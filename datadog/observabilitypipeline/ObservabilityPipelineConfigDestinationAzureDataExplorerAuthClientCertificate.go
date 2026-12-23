// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package observabilitypipeline


type ObservabilityPipelineConfigDestinationAzureDataExplorerAuthClientCertificate struct {
	// The Microsoft Entra application (client) ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#azure_client_id ObservabilityPipeline#azure_client_id}
	AzureClientId *string `field:"required" json:"azureClientId" yaml:"azureClientId"`
	// The Microsoft Entra tenant ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#azure_tenant_id ObservabilityPipeline#azure_tenant_id}
	AzureTenantId *string `field:"required" json:"azureTenantId" yaml:"azureTenantId"`
	// Path to the `.pfx` client certificate file on the Worker.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#certificate_path ObservabilityPipeline#certificate_path}
	CertificatePath *string `field:"required" json:"certificatePath" yaml:"certificatePath"`
	// Name of the environment variable or secret that holds the password for the client certificate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/observability_pipeline#certificate_password_key ObservabilityPipeline#certificate_password_key}
	CertificatePasswordKey *string `field:"optional" json:"certificatePasswordKey" yaml:"certificatePasswordKey"`
}

