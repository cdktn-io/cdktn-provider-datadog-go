// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package fleetaccessscope


type FleetAccessScopeFeatures struct {
	// Whether the scope governs configuration deployments. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/fleet_access_scope#configure FleetAccessScope#configure}
	Configure interface{} `field:"optional" json:"configure" yaml:"configure"`
	// Whether the scope governs Agent upgrade deployments. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/fleet_access_scope#upgrade FleetAccessScope#upgrade}
	Upgrade interface{} `field:"optional" json:"upgrade" yaml:"upgrade"`
}

