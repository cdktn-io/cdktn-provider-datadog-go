// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationelasticcloudaccount

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationElasticCloudAccountConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// Authentication configured on the Elastic Cloud integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_elastic_cloud_account#authentication IntegrationElasticCloudAccount#authentication}
	Authentication *IntegrationElasticCloudAccountAuthentication `field:"required" json:"authentication" yaml:"authentication"`
	// Human-readable name of the Elastic Cloud integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_elastic_cloud_account#name IntegrationElasticCloudAccount#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Settings configured on the Elastic Cloud integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_elastic_cloud_account#settings IntegrationElasticCloudAccount#settings}
	Settings *IntegrationElasticCloudAccountSettings `field:"required" json:"settings" yaml:"settings"`
	// Data Datadog collects from Elastic Cloud, keyed by dataflow id.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_elastic_cloud_account#dataflows IntegrationElasticCloudAccount#dataflows}
	Dataflows *IntegrationElasticCloudAccountDataflows `field:"optional" json:"dataflows" yaml:"dataflows"`
}

