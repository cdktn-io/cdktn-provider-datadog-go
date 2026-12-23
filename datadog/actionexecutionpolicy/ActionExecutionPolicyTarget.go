// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionexecutionpolicy


type ActionExecutionPolicyTarget struct {
	// The tags identifying the target, for example `env:prod` for Agents or `slack_workspace_id:T0123456789` for a Slack workspace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_execution_policy#agent_tags ActionExecutionPolicy#agent_tags}
	AgentTags *[]*string `field:"required" json:"agentTags" yaml:"agentTags"`
	// A human-readable name for the target.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/action_execution_policy#name ActionExecutionPolicy#name}
	Name *string `field:"optional" json:"name" yaml:"name"`
}

