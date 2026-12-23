// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationtemporalcloudopenmetricsaccount

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationTemporalCloudOpenmetricsAccountConfig struct {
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
	// Authentication configured on the Temporal Cloud OpenMetrics integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_temporal_cloud_openmetrics_account#authentication IntegrationTemporalCloudOpenmetricsAccount#authentication}
	Authentication *IntegrationTemporalCloudOpenmetricsAccountAuthentication `field:"required" json:"authentication" yaml:"authentication"`
	// Human-readable name of the Temporal Cloud OpenMetrics integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_temporal_cloud_openmetrics_account#name IntegrationTemporalCloudOpenmetricsAccount#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Settings configured on the Temporal Cloud OpenMetrics integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_temporal_cloud_openmetrics_account#settings IntegrationTemporalCloudOpenmetricsAccount#settings}
	Settings *IntegrationTemporalCloudOpenmetricsAccountSettings `field:"required" json:"settings" yaml:"settings"`
}

