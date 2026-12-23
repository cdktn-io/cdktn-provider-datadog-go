// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionexecutionpolicy

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ActionExecutionPolicyConfig struct {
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
	// action_pattern block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_execution_policy#action_pattern ActionExecutionPolicy#action_pattern}
	ActionPattern *ActionExecutionPolicyActionPattern `field:"required" json:"actionPattern" yaml:"actionPattern"`
	// Whether the policy allows or denies the matched actions. Valid values are `allow`, `deny`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_execution_policy#effect ActionExecutionPolicy#effect}
	Effect *string `field:"required" json:"effect" yaml:"effect"`
	// The name of the execution policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_execution_policy#name ActionExecutionPolicy#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// scope block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_execution_policy#scope ActionExecutionPolicy#scope}
	Scope *ActionExecutionPolicyScope `field:"optional" json:"scope" yaml:"scope"`
	// target block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_execution_policy#target ActionExecutionPolicy#target}
	Target interface{} `field:"optional" json:"target" yaml:"target"`
}

