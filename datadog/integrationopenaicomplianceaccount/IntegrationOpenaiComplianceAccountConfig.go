// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaicomplianceaccount

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationOpenaiComplianceAccountConfig struct {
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
	// Authentication configured on the OpenAI Compliance integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#authentication IntegrationOpenaiComplianceAccount#authentication}
	Authentication *IntegrationOpenaiComplianceAccountAuthentication `field:"required" json:"authentication" yaml:"authentication"`
	// Human-readable name of the OpenAI Compliance integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#name IntegrationOpenaiComplianceAccount#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Settings configured on the OpenAI Compliance integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#settings IntegrationOpenaiComplianceAccount#settings}
	Settings *IntegrationOpenaiComplianceAccountSettings `field:"required" json:"settings" yaml:"settings"`
	// Data Datadog collects from OpenAI Compliance, keyed by dataflow ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#dataflows IntegrationOpenaiComplianceAccount#dataflows}
	Dataflows *IntegrationOpenaiComplianceAccountDataflows `field:"optional" json:"dataflows" yaml:"dataflows"`
}

