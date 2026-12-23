// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaiauditlogsaccount


type IntegrationOpenaiAuditLogsAccountDataflows struct {
	// Audit logs from the OpenAI API Platform, covering API key, project, service account, user, invite, and login activity, along with role assignments, groups, SSO and SCIM, IP allowlist, certificate, and rate limit changes.
	//
	// Use them to investigate administrative activity in [Log Management](https://docs.datadoghq.com/logs/) and build detections in [Cloud SIEM](https://docs.datadoghq.com/security/cloud_siem/). Requires audit logging to be enabled in the OpenAI organization. Without it, this dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_audit_logs_account#openai_audit_logs IntegrationOpenaiAuditLogsAccount#openai_audit_logs}
	OpenaiAuditLogs *IntegrationOpenaiAuditLogsAccountDataflowsOpenaiAuditLogs `field:"required" json:"openaiAuditLogs" yaml:"openaiAuditLogs"`
}

