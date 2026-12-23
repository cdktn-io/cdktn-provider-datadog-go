// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package deploymentgate


type DeploymentGateRuleOptionsMonitorIds struct {
	// Exact group names to evaluate; an empty list evaluates all groups.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/deployment_gate#groups DeploymentGate#groups}
	Groups *[]*string `field:"required" json:"groups" yaml:"groups"`
	// The monitor's decimal ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/deployment_gate#id DeploymentGate#id}
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"required" json:"id" yaml:"id"`
}

