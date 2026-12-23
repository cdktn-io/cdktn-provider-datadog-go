// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package telemetryquota


type TelemetryQuotaNotificationThresholds struct {
	// The notification targets, such as `@user@example.com` or `@slack-channel`. Between 1 and 10 targets, each at most 200 characters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/telemetry_quota#targets TelemetryQuota#targets}
	Targets *[]*string `field:"required" json:"targets" yaml:"targets"`
	// The percentage of the quota limit at which notifications are sent. Value must be between 0 and 150.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/telemetry_quota#threshold TelemetryQuota#threshold}
	Threshold *float64 `field:"required" json:"threshold" yaml:"threshold"`
}

