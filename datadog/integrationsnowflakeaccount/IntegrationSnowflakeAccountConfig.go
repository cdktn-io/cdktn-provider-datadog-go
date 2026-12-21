// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationsnowflakeaccount

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationSnowflakeAccountConfig struct {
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
	// Authentication configured on the Snowflake integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#authentication IntegrationSnowflakeAccount#authentication}
	Authentication *IntegrationSnowflakeAccountAuthentication `field:"required" json:"authentication" yaml:"authentication"`
	// Human-readable name of the Snowflake integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#name IntegrationSnowflakeAccount#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Settings configured on the Snowflake integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#settings IntegrationSnowflakeAccount#settings}
	Settings *IntegrationSnowflakeAccountSettings `field:"required" json:"settings" yaml:"settings"`
	// Data Datadog collects from Snowflake, keyed by dataflow id.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_snowflake_account#dataflows IntegrationSnowflakeAccount#dataflows}
	Dataflows *IntegrationSnowflakeAccountDataflows `field:"optional" json:"dataflows" yaml:"dataflows"`
}

