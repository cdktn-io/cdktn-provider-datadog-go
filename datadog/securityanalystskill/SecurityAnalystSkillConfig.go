// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package securityanalystskill

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type SecurityAnalystSkillConfig struct {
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
	// The steps Bits Security Analyst follows.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_analyst_skill#content SecurityAnalystSkill#content}
	Content *string `field:"required" json:"content" yaml:"content"`
	// The name of the skill, unique in the organization.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_analyst_skill#name SecurityAnalystSkill#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The status of a skill.
	//
	// Bits Security Analyst follows `enabled` skills only. These operations only
	// ever return `enabled` or `disabled`: entries awaiting review in Datadog never appear in them. Valid values are `disabled`, `enabled`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_analyst_skill#status SecurityAnalystSkill#status}
	Status *string `field:"required" json:"status" yaml:"status"`
	// The signal tags the skill applies to, as `key:value` or `key:*`, in lowercase.
	//
	// Empty when the skill
	// applies to every investigation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_analyst_skill#tags SecurityAnalystSkill#tags}
	Tags *[]*string `field:"optional" json:"tags" yaml:"tags"`
}

