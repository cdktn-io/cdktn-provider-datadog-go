// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionexecutionpolicy


type ActionExecutionPolicyActionPattern struct {
	// The fully qualified action names this policy matches.
	//
	// Use `*` to match all actions of the integration, or a fully qualified name prefixed with the integration's action namespace (for example `com.datadoghq.script.*` for the Script integration).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_execution_policy#action_fqns ActionExecutionPolicy#action_fqns}
	ActionFqns *[]*string `field:"required" json:"actionFqns" yaml:"actionFqns"`
	// The integration the actions belong to. Valid values are `INTEGRATION_KUBERNETES`, `INTEGRATION_SCRIPT`, `INTEGRATION_REMOTE_ACTION`, `INTEGRATION_SLACK`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_execution_policy#integration ActionExecutionPolicy#integration}
	Integration *string `field:"required" json:"integration" yaml:"integration"`
}

