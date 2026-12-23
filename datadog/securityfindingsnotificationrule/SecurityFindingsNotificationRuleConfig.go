// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package securityfindingsnotificationrule

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type SecurityFindingsNotificationRuleConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// How the rule groups notifications.
	//
	// When the window is not `0`, all new findings within the window are sent as one notification.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_findings_notification_rule#aggregation SecurityFindingsNotificationRule#aggregation}
	Aggregation *SecurityFindingsNotificationRuleAggregation `field:"required" json:"aggregation" yaml:"aggregation"`
	// The name of the notification rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_findings_notification_rule#name SecurityFindingsNotificationRule#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The routing configuration for the notification rule: either manual routing with the targets to notify, or dynamic routing with a fallback target.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_findings_notification_rule#routing SecurityFindingsNotificationRule#routing}
	Routing *SecurityFindingsNotificationRuleRouting `field:"required" json:"routing" yaml:"routing"`
	// The findings the rule sends notifications for, by finding types and an optional search query.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_findings_notification_rule#rule SecurityFindingsNotificationRule#rule}
	Rule *SecurityFindingsNotificationRuleRule `field:"required" json:"rule" yaml:"rule"`
	// Whether the notification rule is enabled. When `false`, the rule doesn't generate notifications. Defaults to `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_findings_notification_rule#enabled SecurityFindingsNotificationRule#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
}

