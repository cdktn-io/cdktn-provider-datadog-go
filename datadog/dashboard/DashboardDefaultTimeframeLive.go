// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardDefaultTimeframeLive struct {
	// Unit of the live timeframe span. Valid values are `minute`, `hour`, `day`, `week`, `month`, `year`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#unit Dashboard#unit}
	Unit *string `field:"required" json:"unit" yaml:"unit"`
	// Value of the live timeframe span.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#value Dashboard#value}
	Value *float64 `field:"required" json:"value" yaml:"value"`
}

