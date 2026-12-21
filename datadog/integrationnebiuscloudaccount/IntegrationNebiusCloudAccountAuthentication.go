// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationnebiuscloudaccount


type IntegrationNebiusCloudAccountAuthentication struct {
	// The service-account key pair authentication method configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_nebius_cloud_account#nebius_cloud_integration_account_service_account_auth IntegrationNebiusCloudAccount#nebius_cloud_integration_account_service_account_auth}
	NebiusCloudIntegrationAccountServiceAccountAuth *IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuth `field:"optional" json:"nebiusCloudIntegrationAccountServiceAccountAuth" yaml:"nebiusCloudIntegrationAccountServiceAccountAuth"`
}

