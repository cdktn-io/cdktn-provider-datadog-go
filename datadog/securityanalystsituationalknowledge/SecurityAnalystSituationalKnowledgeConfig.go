// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package securityanalystsituationalknowledge

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type SecurityAnalystSituationalKnowledgeConfig struct {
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
	// The note Bits Security Analyst reads.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_analyst_situational_knowledge#content SecurityAnalystSituationalKnowledge#content}
	Content *string `field:"required" json:"content" yaml:"content"`
	// The status of an entry.
	//
	// Bits Security Analyst reads `enabled` entries only. These operations only ever
	// return `enabled` or `disabled`: entries awaiting review in Datadog never appear in them. An entry past its
	// `expiration_time` keeps its status, and Bits Security Analyst no longer reads it. Valid values are `disabled`, `enabled`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_analyst_situational_knowledge#status SecurityAnalystSituationalKnowledge#status}
	Status *string `field:"required" json:"status" yaml:"status"`
	// The data source the entry is about. `null` when none is set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_analyst_situational_knowledge#applicable_datasource SecurityAnalystSituationalKnowledge#applicable_datasource}
	ApplicableDatasource *string `field:"optional" json:"applicableDatasource" yaml:"applicableDatasource"`
	// When the entry expires. `null` when it never expires. Must have at most millisecond precision.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_analyst_situational_knowledge#expiration_time SecurityAnalystSituationalKnowledge#expiration_time}
	ExpirationTime *string `field:"optional" json:"expirationTime" yaml:"expirationTime"`
	// The tags of the entry. Empty when the entry has none.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_analyst_situational_knowledge#tags SecurityAnalystSituationalKnowledge#tags}
	Tags *[]*string `field:"optional" json:"tags" yaml:"tags"`
	// The title of the entry. `null` when the entry has none.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_analyst_situational_knowledge#title SecurityAnalystSituationalKnowledge#title}
	Title *string `field:"optional" json:"title" yaml:"title"`
}

