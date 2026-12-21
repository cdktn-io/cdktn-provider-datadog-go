// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package csmthreatsagentrule


type CsmThreatsAgentRuleActionsNetworkFilter struct {
	// The BPF filter expression that selects the network traffic, for example `tcp port 4444`. Required in a network_filter action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/csm_threats_agent_rule#filter CsmThreatsAgentRule#filter}
	Filter *string `field:"optional" json:"filter" yaml:"filter"`
	// The policy to apply to the matching network traffic. Valid values are `drop`, `allow`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/csm_threats_agent_rule#policy CsmThreatsAgentRule#policy}
	Policy *string `field:"optional" json:"policy" yaml:"policy"`
	// The scope of the network filter action. Valid values are `process`, `cgroup`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/csm_threats_agent_rule#scope CsmThreatsAgentRule#scope}
	Scope *string `field:"optional" json:"scope" yaml:"scope"`
}

