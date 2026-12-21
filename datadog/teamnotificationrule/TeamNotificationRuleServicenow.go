// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package teamnotificationrule


type TeamNotificationRuleServicenow struct {
	// ServiceNow template handle names to use for notifications.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/team_notification_rule#templates TeamNotificationRule#templates}
	Templates *[]*string `field:"optional" json:"templates" yaml:"templates"`
}

