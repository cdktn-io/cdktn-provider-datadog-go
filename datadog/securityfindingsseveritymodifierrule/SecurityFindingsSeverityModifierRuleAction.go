// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package securityfindingsseveritymodifierrule


type SecurityFindingsSeverityModifierRuleAction struct {
	// Sets matched findings to a fixed severity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_findings_severity_modifier_rule#set SecurityFindingsSeverityModifierRule#set}
	Set *SecurityFindingsSeverityModifierRuleActionSet `field:"optional" json:"set" yaml:"set"`
	// Shifts matched findings up or down by one severity rank.
	//
	// Shifting down stops at the lowest severity available for the finding type, for example `low` for `iac_misconfiguration`, `runtime_code_vulnerability`, `secret`, and `static_code_vulnerability` findings. A rule that wouldn't change the severity of the matched finding doesn't match it, so Datadog checks the next rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_findings_severity_modifier_rule#shift SecurityFindingsSeverityModifierRule#shift}
	Shift *SecurityFindingsSeverityModifierRuleActionShift `field:"optional" json:"shift" yaml:"shift"`
}

