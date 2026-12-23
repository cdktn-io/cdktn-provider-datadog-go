// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationelasticcloudaccount


type IntegrationElasticCloudAccountSettings struct {
	// Elastic Cloud deployment URL.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_elastic_cloud_account#url IntegrationElasticCloudAccount#url}
	Url *string `field:"required" json:"url" yaml:"url"`
	// Comma-separated list of custom tags for this Elastic Cloud deployment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_elastic_cloud_account#tags IntegrationElasticCloudAccount#tags}
	Tags *string `field:"optional" json:"tags" yaml:"tags"`
}

