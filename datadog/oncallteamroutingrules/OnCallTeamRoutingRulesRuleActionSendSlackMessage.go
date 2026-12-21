// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package oncallteamroutingrules


type OnCallTeamRoutingRulesRuleActionSendSlackMessage struct {
	// Slack channel ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/on_call_team_routing_rules#channel OnCallTeamRoutingRules#channel}
	Channel *string `field:"optional" json:"channel" yaml:"channel"`
	// Whether to include the page description in the Slack message. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/on_call_team_routing_rules#include_description OnCallTeamRoutingRules#include_description}
	IncludeDescription interface{} `field:"optional" json:"includeDescription" yaml:"includeDescription"`
	// Whether to include the page source in the Slack message. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/on_call_team_routing_rules#include_source OnCallTeamRoutingRules#include_source}
	IncludeSource interface{} `field:"optional" json:"includeSource" yaml:"includeSource"`
	// Whether to mirror replies in the Slack thread to the page timeline. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/on_call_team_routing_rules#mirror_replies OnCallTeamRoutingRules#mirror_replies}
	MirrorReplies interface{} `field:"optional" json:"mirrorReplies" yaml:"mirrorReplies"`
	// Slack workspace ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/on_call_team_routing_rules#workspace OnCallTeamRoutingRules#workspace}
	Workspace *string `field:"optional" json:"workspace" yaml:"workspace"`
}

