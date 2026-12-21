// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package rumretentionquota


type RumRetentionQuotaCustom struct {
	// The time of day the quota resets, in `HH:MM` format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/rum_retention_quota#daily_reset_time RumRetentionQuota#daily_reset_time}
	DailyResetTime *string `field:"required" json:"dailyResetTime" yaml:"dailyResetTime"`
	// The UTC offset for `daily_reset_time`, in `±HH:MM` format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/rum_retention_quota#daily_reset_timezone RumRetentionQuota#daily_reset_timezone}
	DailyResetTimezone *string `field:"required" json:"dailyResetTimezone" yaml:"dailyResetTimezone"`
	// The action taken after the quota is reached. Valid values are `stop`, `slowdown`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/rum_retention_quota#quota_reached_action RumRetentionQuota#quota_reached_action}
	QuotaReachedAction *string `field:"required" json:"quotaReachedAction" yaml:"quotaReachedAction"`
	// The maximum number of sessions to retain within the window.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/rum_retention_quota#session_limit RumRetentionQuota#session_limit}
	SessionLimit *float64 `field:"required" json:"sessionLimit" yaml:"sessionLimit"`
	// The window over which the quota resets. Valid values are `daily`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/rum_retention_quota#window_type RumRetentionQuota#window_type}
	WindowType *string `field:"required" json:"windowType" yaml:"windowType"`
}

