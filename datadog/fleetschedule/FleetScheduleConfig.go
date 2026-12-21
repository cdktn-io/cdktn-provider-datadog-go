// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package fleetschedule

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type FleetScheduleConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// Human-readable name for the schedule. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/fleet_schedule#name FleetSchedule#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Datadog host query used to select the Agent upgrade targets. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/fleet_schedule#query FleetSchedule#query}
	Query *string `field:"required" json:"query" yaml:"query"`
	// Weekly recurrence and maintenance-window configuration for the schedule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/fleet_schedule#rule FleetSchedule#rule}
	Rule *FleetScheduleRule `field:"required" json:"rule" yaml:"rule"`
	// Whether the schedule creates deployments.
	//
	// Valid values are `active` and `inactive`. The API default is used when omitted. Valid values are `active`, `inactive`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/fleet_schedule#status FleetSchedule#status}
	Status *string `field:"optional" json:"status" yaml:"status"`
	// Number of major Agent versions behind the latest version to target: `0`, `1`, or `2`.
	//
	// The API default is used when omitted. Value must be between 0 and 2.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/fleet_schedule#version_to_latest FleetSchedule#version_to_latest}
	VersionToLatest *float64 `field:"optional" json:"versionToLatest" yaml:"versionToLatest"`
}

