// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationcoreweavecloudaccount

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationCoreweaveCloudAccountConfig struct {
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
	// Authentication configured on the CoreWeave integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_coreweave_cloud_account#authentication IntegrationCoreweaveCloudAccount#authentication}
	Authentication *IntegrationCoreweaveCloudAccountAuthentication `field:"required" json:"authentication" yaml:"authentication"`
	// Human-readable name of the CoreWeave integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_coreweave_cloud_account#name IntegrationCoreweaveCloudAccount#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Settings configured on the CoreWeave integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_coreweave_cloud_account#settings IntegrationCoreweaveCloudAccount#settings}
	Settings *IntegrationCoreweaveCloudAccountSettings `field:"required" json:"settings" yaml:"settings"`
	// Data Datadog collects from CoreWeave, keyed by dataflow id.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_coreweave_cloud_account#dataflows IntegrationCoreweaveCloudAccount#dataflows}
	Dataflows *IntegrationCoreweaveCloudAccountDataflows `field:"optional" json:"dataflows" yaml:"dataflows"`
}

