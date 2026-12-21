// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package securityfindingsinboxrule


type SecurityFindingsInboxRuleAction struct {
	// An optional description providing more context for the rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/security_findings_inbox_rule#description SecurityFindingsInboxRule#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
}

