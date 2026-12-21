// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package csmthreatsagentrule


type CsmThreatsAgentRuleActionsKill struct {
	// Whether to disable the container disarmer, which stops the kill action when too many distinct containers trigger it.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/csm_threats_agent_rule#disable_container_disarmer CsmThreatsAgentRule#disable_container_disarmer}
	DisableContainerDisarmer interface{} `field:"optional" json:"disableContainerDisarmer" yaml:"disableContainerDisarmer"`
	// Whether to disable the executable disarmer, which stops the kill action when too many distinct executables trigger it.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/csm_threats_agent_rule#disable_executable_disarmer CsmThreatsAgentRule#disable_executable_disarmer}
	DisableExecutableDisarmer interface{} `field:"optional" json:"disableExecutableDisarmer" yaml:"disableExecutableDisarmer"`
	// The scope of the kill action. Valid values are `process`, `cgroup`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/csm_threats_agent_rule#scope CsmThreatsAgentRule#scope}
	Scope *string `field:"optional" json:"scope" yaml:"scope"`
	// The signal to send to the process, for example SIGKILL or SIGTERM. Required in a kill action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/csm_threats_agent_rule#signal CsmThreatsAgentRule#signal}
	Signal *string `field:"optional" json:"signal" yaml:"signal"`
}

