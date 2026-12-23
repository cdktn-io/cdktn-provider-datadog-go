// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package securityfindingsseveritymodifierrulesorder

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type SecurityFindingsSeverityModifierRulesOrderConfig struct {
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
	// A unique identifier for the order resource. This field has no server-side equivalent; Datadog recommends matching the resource name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_findings_severity_modifier_rules_order#name SecurityFindingsSeverityModifierRulesOrder#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The ordered list of all severity modifier rule IDs.
	//
	// The first ID is evaluated first. Every severity modifier rule must be listed exactly once; the request fails with a `422` error if a rule is missing, unknown, or duplicated, and the order doesn't change.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_findings_severity_modifier_rules_order#rule_ids SecurityFindingsSeverityModifierRulesOrder#rule_ids}
	RuleIds *[]*string `field:"required" json:"ruleIds" yaml:"ruleIds"`
}

