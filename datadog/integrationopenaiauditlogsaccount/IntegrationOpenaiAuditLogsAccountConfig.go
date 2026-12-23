// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaiauditlogsaccount

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationOpenaiAuditLogsAccountConfig struct {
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
	// Authentication configured on the OpenAI Audit Logs integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_audit_logs_account#authentication IntegrationOpenaiAuditLogsAccount#authentication}
	Authentication *IntegrationOpenaiAuditLogsAccountAuthentication `field:"required" json:"authentication" yaml:"authentication"`
	// Data Datadog collects from OpenAI Audit Logs, keyed by dataflow ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_audit_logs_account#dataflows IntegrationOpenaiAuditLogsAccount#dataflows}
	Dataflows *IntegrationOpenaiAuditLogsAccountDataflows `field:"required" json:"dataflows" yaml:"dataflows"`
	// Human-readable name of the OpenAI Audit Logs integration account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_audit_logs_account#name IntegrationOpenaiAuditLogsAccount#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

