// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationcoreweavecloudaccount


type IntegrationCoreweaveCloudAccountAuthentication struct {
	// The API token authentication method configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_coreweave_cloud_account#core_weave_cloud_integration_account_api_token_auth IntegrationCoreweaveCloudAccount#core_weave_cloud_integration_account_api_token_auth}
	CoreWeaveCloudIntegrationAccountApiTokenAuth *IntegrationCoreweaveCloudAccountAuthenticationCoreWeaveCloudIntegrationAccountApiTokenAuth `field:"optional" json:"coreWeaveCloudIntegrationAccountApiTokenAuth" yaml:"coreWeaveCloudIntegrationAccountApiTokenAuth"`
}

