// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package csmthreatsagentrule


type CsmThreatsAgentRuleActions struct {
	// hash block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/csm_threats_agent_rule#hash CsmThreatsAgentRule#hash}
	Hash *CsmThreatsAgentRuleActionsHash `field:"optional" json:"hash" yaml:"hash"`
	// kill block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/csm_threats_agent_rule#kill CsmThreatsAgentRule#kill}
	Kill *CsmThreatsAgentRuleActionsKill `field:"optional" json:"kill" yaml:"kill"`
	// network_filter block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/csm_threats_agent_rule#network_filter CsmThreatsAgentRule#network_filter}
	NetworkFilter *CsmThreatsAgentRuleActionsNetworkFilter `field:"optional" json:"networkFilter" yaml:"networkFilter"`
	// set block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/csm_threats_agent_rule#set CsmThreatsAgentRule#set}
	Set *CsmThreatsAgentRuleActionsSet `field:"optional" json:"set" yaml:"set"`
}

