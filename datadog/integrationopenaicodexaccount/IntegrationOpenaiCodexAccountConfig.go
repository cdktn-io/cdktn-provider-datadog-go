// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaicodexaccount

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationOpenaiCodexAccountConfig struct {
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
	// Authentication configured on the OpenAI Codex integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_openai_codex_account#authentication IntegrationOpenaiCodexAccount#authentication}
	Authentication *IntegrationOpenaiCodexAccountAuthentication `field:"required" json:"authentication" yaml:"authentication"`
	// Human-readable name of the OpenAI Codex integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_openai_codex_account#name IntegrationOpenaiCodexAccount#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Settings configured on the OpenAI Codex integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_openai_codex_account#settings IntegrationOpenaiCodexAccount#settings}
	Settings *IntegrationOpenaiCodexAccountSettings `field:"required" json:"settings" yaml:"settings"`
	// Data Datadog collects from OpenAI Codex, keyed by dataflow ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_openai_codex_account#dataflows IntegrationOpenaiCodexAccount#dataflows}
	Dataflows *IntegrationOpenaiCodexAccountDataflows `field:"optional" json:"dataflows" yaml:"dataflows"`
}

