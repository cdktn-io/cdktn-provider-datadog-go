// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package downtimeschedule


type DowntimeScheduleRunAs struct {
	// Principals the downtime runs as, formatted as `user:<user_uuid>`. Currently supports a single user principal.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/downtime_schedule#principals DowntimeSchedule#principals}
	Principals *[]*string `field:"optional" json:"principals" yaml:"principals"`
}

