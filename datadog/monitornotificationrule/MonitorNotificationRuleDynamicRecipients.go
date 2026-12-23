// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitornotificationrule


type MonitorNotificationRuleDynamicRecipients struct {
	// Recipients to notify when no owner can be resolved from the alert.
	//
	// Uses the same format as the monitor `message` field. Must not start with an '@'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/monitor_notification_rule#fallback_recipients MonitorNotificationRule#fallback_recipients}
	FallbackRecipients *[]*string `field:"required" json:"fallbackRecipients" yaml:"fallbackRecipients"`
	// How owners are resolved: `team` routes to the teams in the alert's `team` tag, and `service` routes to the owners of the service in the alert's `service` tag.
	//
	// Valid values are `team`, `service`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/monitor_notification_rule#type MonitorNotificationRule#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The notification channel types to route to.
	//
	// Each channel type must already be set up for the organization. When omitted, notifications are routed to all channel types, including channel types set up later.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/monitor_notification_rule#channel_types MonitorNotificationRule#channel_types}
	ChannelTypes *[]*string `field:"optional" json:"channelTypes" yaml:"channelTypes"`
}

