// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitornotificationrule


type MonitorNotificationRuleBundleConfig struct {
	// Duration of the bundling period.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/monitor_notification_rule#duration MonitorNotificationRule#duration}
	Duration *float64 `field:"optional" json:"duration" yaml:"duration"`
	// Whether alert bundling is enabled for this rule.
	//
	// **Note**: This field is in preview and is subject to change. If you have any feedback, contact [Datadog support](https://docs.datadoghq.com/help/).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/monitor_notification_rule#enabled MonitorNotificationRule#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
}

