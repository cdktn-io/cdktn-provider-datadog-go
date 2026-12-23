// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationnebiuscloudaccount

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationNebiusCloudAccountConfig struct {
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
	// Authentication configured on the Nebius Cloud integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#authentication IntegrationNebiusCloudAccount#authentication}
	Authentication *IntegrationNebiusCloudAccountAuthentication `field:"required" json:"authentication" yaml:"authentication"`
	// Human-readable name of the Nebius Cloud integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#name IntegrationNebiusCloudAccount#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Settings configured on the Nebius Cloud integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#settings IntegrationNebiusCloudAccount#settings}
	Settings *IntegrationNebiusCloudAccountSettings `field:"required" json:"settings" yaml:"settings"`
	// Data Datadog collects from Nebius Cloud, keyed by dataflow id.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#dataflows IntegrationNebiusCloudAccount#dataflows}
	Dataflows *IntegrationNebiusCloudAccountDataflows `field:"optional" json:"dataflows" yaml:"dataflows"`
}

