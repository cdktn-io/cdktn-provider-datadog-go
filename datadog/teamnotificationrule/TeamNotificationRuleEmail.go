// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package teamnotificationrule


type TeamNotificationRuleEmail struct {
	// Whether to send email notifications to team members when alerts are triggered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/team_notification_rule#enabled TeamNotificationRule#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// A single email address to send notifications to instead of all team members.
	//
	// Requires `enabled` to be `true`. When omitted, notifications are sent to all team members.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/team_notification_rule#recipient_email TeamNotificationRule#recipient_email}
	RecipientEmail *string `field:"optional" json:"recipientEmail" yaml:"recipientEmail"`
}

