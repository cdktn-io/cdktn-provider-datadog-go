// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationanthropicusageandcostsaccount

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationAnthropicUsageAndCostsAccountConfig struct {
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
	// Authentication configured on the Anthropic Usage and Costs integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_anthropic_usage_and_costs_account#authentication IntegrationAnthropicUsageAndCostsAccount#authentication}
	Authentication *IntegrationAnthropicUsageAndCostsAccountAuthentication `field:"required" json:"authentication" yaml:"authentication"`
	// Human-readable name of the Anthropic Usage and Costs integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_anthropic_usage_and_costs_account#name IntegrationAnthropicUsageAndCostsAccount#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Data Datadog collects from Anthropic Usage and Costs, keyed by dataflow ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_anthropic_usage_and_costs_account#dataflows IntegrationAnthropicUsageAndCostsAccount#dataflows}
	Dataflows *IntegrationAnthropicUsageAndCostsAccountDataflows `field:"optional" json:"dataflows" yaml:"dataflows"`
}

