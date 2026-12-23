// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionexecutionpolicy


type ActionExecutionPolicyScopeScriptsRule struct {
	// The script names this rule applies to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_execution_policy#target_script_names ActionExecutionPolicy#target_script_names}
	TargetScriptNames *[]*string `field:"required" json:"targetScriptNames" yaml:"targetScriptNames"`
}

