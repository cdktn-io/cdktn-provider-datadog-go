// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package securityfindingsnotificationrule


type SecurityFindingsNotificationRuleAggregation struct {
	// The time window in milliseconds during which new findings are grouped into one notification.
	//
	// `0` sends one notification per new finding. Any other value must be between `1800000` (30 minutes) and `1209600000` (14 days), both bounds included; values between `1` and `1799999` are not supported. Must be `0` when the routing mode is `dynamic`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_findings_notification_rule#window SecurityFindingsNotificationRule#window}
	Window *float64 `field:"required" json:"window" yaml:"window"`
}

