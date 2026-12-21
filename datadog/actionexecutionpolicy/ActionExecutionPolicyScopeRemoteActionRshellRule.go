// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionexecutionpolicy


type ActionExecutionPolicyScopeRemoteActionRshellRule struct {
	// The level of remote shell access granted for the target paths. Valid values are `read_only`, `read_write`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_execution_policy#access ActionExecutionPolicy#access}
	Access *string `field:"required" json:"access" yaml:"access"`
	// The filesystem paths this rule applies to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_execution_policy#target_paths ActionExecutionPolicy#target_paths}
	TargetPaths *[]*string `field:"required" json:"targetPaths" yaml:"targetPaths"`
}

