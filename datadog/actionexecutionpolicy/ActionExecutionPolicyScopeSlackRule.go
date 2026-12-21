// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionexecutionpolicy


type ActionExecutionPolicyScopeSlackRule struct {
	// The channel name selectors this rule applies to, for example `incident-*`. Use `*` to match any channel name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_execution_policy#channel_name_selectors ActionExecutionPolicy#channel_name_selectors}
	ChannelNameSelectors *[]*string `field:"required" json:"channelNameSelectors" yaml:"channelNameSelectors"`
}

