// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package fleetschedule


type FleetScheduleRule struct {
	// Days when the schedule may run. Valid values are `Mon`, `Tue`, `Wed`, `Thu`, `Fri`, `Sat`, and `Sun`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/fleet_schedule#days_of_week FleetSchedule#days_of_week}
	DaysOfWeek *[]*string `field:"required" json:"daysOfWeek" yaml:"daysOfWeek"`
	// Duration of the maintenance window in minutes. Value must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/fleet_schedule#maintenance_window_duration FleetSchedule#maintenance_window_duration}
	MaintenanceWindowDuration *float64 `field:"required" json:"maintenanceWindowDuration" yaml:"maintenanceWindowDuration"`
	// Start of the maintenance window in 24-hour `HH:MM` format. Must use HH:MM format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/fleet_schedule#start_maintenance_window FleetSchedule#start_maintenance_window}
	StartMaintenanceWindow *string `field:"required" json:"startMaintenanceWindow" yaml:"startMaintenanceWindow"`
	// IANA time zone used to interpret the maintenance window, for example `America/New_York` or `UTC`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/fleet_schedule#timezone FleetSchedule#timezone}
	Timezone *string `field:"required" json:"timezone" yaml:"timezone"`
}

