// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionexecutionpolicy


type ActionExecutionPolicyScope struct {
	// kubernetes block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_execution_policy#kubernetes ActionExecutionPolicy#kubernetes}
	Kubernetes *ActionExecutionPolicyScopeKubernetes `field:"optional" json:"kubernetes" yaml:"kubernetes"`
	// remote_action_rshell block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_execution_policy#remote_action_rshell ActionExecutionPolicy#remote_action_rshell}
	RemoteActionRshell *ActionExecutionPolicyScopeRemoteActionRshell `field:"optional" json:"remoteActionRshell" yaml:"remoteActionRshell"`
	// scripts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_execution_policy#scripts ActionExecutionPolicy#scripts}
	Scripts *ActionExecutionPolicyScopeScripts `field:"optional" json:"scripts" yaml:"scripts"`
	// slack block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_execution_policy#slack ActionExecutionPolicy#slack}
	Slack *ActionExecutionPolicyScopeSlack `field:"optional" json:"slack" yaml:"slack"`
}

