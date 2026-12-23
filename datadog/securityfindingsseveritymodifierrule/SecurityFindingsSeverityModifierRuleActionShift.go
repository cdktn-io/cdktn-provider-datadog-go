// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package securityfindingsseveritymodifierrule


type SecurityFindingsSeverityModifierRuleActionShift struct {
	// The direction in which to shift the severity of matched findings by one rank.
	//
	// Shifting down stops at the lowest severity available for the finding type. Valid values are `up_one`, `down_one`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_findings_severity_modifier_rule#severity_delta SecurityFindingsSeverityModifierRule#severity_delta}
	SeverityDelta *string `field:"required" json:"severityDelta" yaml:"severityDelta"`
	// An optional free-form explanation for the severity change.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_findings_severity_modifier_rule#description SecurityFindingsSeverityModifierRule#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
}

