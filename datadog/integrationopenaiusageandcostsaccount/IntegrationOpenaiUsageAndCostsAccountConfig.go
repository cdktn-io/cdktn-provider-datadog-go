// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaiusageandcostsaccount

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationOpenaiUsageAndCostsAccountConfig struct {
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
	// Authentication configured on the OpenAI Usage and Costs integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_usage_and_costs_account#authentication IntegrationOpenaiUsageAndCostsAccount#authentication}
	Authentication *IntegrationOpenaiUsageAndCostsAccountAuthentication `field:"required" json:"authentication" yaml:"authentication"`
	// Human-readable name of the OpenAI Usage and Costs integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_usage_and_costs_account#name IntegrationOpenaiUsageAndCostsAccount#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Settings configured on the OpenAI Usage and Costs integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_usage_and_costs_account#settings IntegrationOpenaiUsageAndCostsAccount#settings}
	Settings *IntegrationOpenaiUsageAndCostsAccountSettings `field:"required" json:"settings" yaml:"settings"`
	// Data Datadog collects from OpenAI Usage and Costs, keyed by dataflow ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_usage_and_costs_account#dataflows IntegrationOpenaiUsageAndCostsAccount#dataflows}
	Dataflows *IntegrationOpenaiUsageAndCostsAccountDataflows `field:"optional" json:"dataflows" yaml:"dataflows"`
}

