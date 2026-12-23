// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package oncallschedule

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type OnCallScheduleConfig struct {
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
	// A human-readable name for the new schedule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/on_call_schedule#name OnCallSchedule#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The time zone in which the schedule is defined.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/on_call_schedule#time_zone OnCallSchedule#time_zone}
	TimeZone *string `field:"required" json:"timeZone" yaml:"timeZone"`
	// layer block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/on_call_schedule#layer OnCallSchedule#layer}
	Layer interface{} `field:"optional" json:"layer" yaml:"layer"`
	// The maximum number of users who can be on call at the same time.
	//
	// Must be no greater than the number of layers. When omitted, the API default (`1`) applies. Value must be between 1 and 10.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/on_call_schedule#max_responders OnCallSchedule#max_responders}
	MaxResponders *float64 `field:"optional" json:"maxResponders" yaml:"maxResponders"`
	// A list of team ids associated with the schedule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/on_call_schedule#teams OnCallSchedule#teams}
	Teams *[]*string `field:"optional" json:"teams" yaml:"teams"`
}

