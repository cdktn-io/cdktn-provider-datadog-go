// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitornotificationrule


type MonitorNotificationRuleRuleOptions struct {
	// Whether notifications from this rule are threaded.
	//
	// When `true`, follow-up notifications for the same monitor alert are posted in Slack as replies to the first notification. Cannot be `true` when `bundle_config` is set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/monitor_notification_rule#is_threaded MonitorNotificationRule#is_threaded}
	IsThreaded interface{} `field:"required" json:"isThreaded" yaml:"isThreaded"`
}

