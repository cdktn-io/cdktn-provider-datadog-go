// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationelasticcloudaccount


type IntegrationElasticCloudAccountAuthentication struct {
	// The basic authentication method and username configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_elastic_cloud_account#elastic_cloud_integration_account_basic_auth IntegrationElasticCloudAccount#elastic_cloud_integration_account_basic_auth}
	ElasticCloudIntegrationAccountBasicAuth *IntegrationElasticCloudAccountAuthenticationElasticCloudIntegrationAccountBasicAuth `field:"optional" json:"elasticCloudIntegrationAccountBasicAuth" yaml:"elasticCloudIntegrationAccountBasicAuth"`
}

