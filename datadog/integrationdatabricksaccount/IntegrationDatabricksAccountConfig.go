// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationdatabricksaccount

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationDatabricksAccountConfig struct {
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
	// Authentication configured on the Databricks integration account.
	//
	// A `bearer_token` method indicates an account still on token authentication, which Databricks accepts only on accounts that already use it.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_databricks_account#authentication IntegrationDatabricksAccount#authentication}
	Authentication *IntegrationDatabricksAccountAuthentication `field:"required" json:"authentication" yaml:"authentication"`
	// Human-readable name of the Databricks integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_databricks_account#name IntegrationDatabricksAccount#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Settings configured on the Databricks integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_databricks_account#settings IntegrationDatabricksAccount#settings}
	Settings *IntegrationDatabricksAccountSettings `field:"required" json:"settings" yaml:"settings"`
	// Data Datadog collects from Databricks, keyed by dataflow id.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_databricks_account#dataflows IntegrationDatabricksAccount#dataflows}
	Dataflows *IntegrationDatabricksAccountDataflows `field:"optional" json:"dataflows" yaml:"dataflows"`
}

