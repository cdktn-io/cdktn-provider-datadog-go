// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaiauditlogsaccount


type IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuth struct {
	// The authentication method type. Valid values are `bearer_token`. Defaults to `"bearer_token"`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_audit_logs_account#auth_type IntegrationOpenaiAuditLogsAccount#auth_type}
	AuthType *string `field:"optional" json:"authType" yaml:"authType"`
	// OpenAI Admin API key (prefix `sk-admin-`) created by an organization owner in the OpenAI Platform under **Organization settings > Admin keys**.
	//
	// An invalid, revoked, or project API key, or a key without organization owner access, is rejected with a `422` response. Exactly one of `token` or `token_wo` must be set. Prefer `token_wo`, which Terraform 1.11+ keeps out of state; this attribute is stored in Terraform state.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_audit_logs_account#token IntegrationOpenaiAuditLogsAccount#token}
	Token *string `field:"optional" json:"token" yaml:"token"`
	// OpenAI Admin API key (prefix `sk-admin-`) created by an organization owner in the OpenAI Platform under **Organization settings > Admin keys**.
	//
	// An invalid, revoked, or project API key, or a key without organization owner access, is rejected with a `422` response. This write-only value is not stored in Terraform state. Requires Terraform 1.11+.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_audit_logs_account#token_wo IntegrationOpenaiAuditLogsAccount#token_wo}
	TokenWo *string `field:"optional" json:"tokenWo" yaml:"tokenWo"`
	// Version trigger for token_wo rotation. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_audit_logs_account#token_wo_version IntegrationOpenaiAuditLogsAccount#token_wo_version}
	TokenWoVersion *string `field:"optional" json:"tokenWoVersion" yaml:"tokenWoVersion"`
}

