// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaicomplianceaccount


type IntegrationOpenaiComplianceAccountDataflows struct {
	// ChatGPT conversation messages, shown in Agent Console.
	//
	// Requires the `chatgpt.enterprise.compliance_logs_platform.conversation_message.read` scope on the API key. Without it, this dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#openai_compliance_agent_console IntegrationOpenaiComplianceAccount#openai_compliance_agent_console}
	OpenaiComplianceAgentConsole *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAgentConsole `field:"optional" json:"openaiComplianceAgentConsole" yaml:"openaiComplianceAgentConsole"`
	// Connector linking and unlinking activity, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Logs appear only when the corresponding activity occurs in the workspace. Requires the `chatgpt.enterprise.compliance_logs_platform.app_auth_log.read` scope on the API key. Without it, this dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#openai_compliance_app_auth_logs IntegrationOpenaiComplianceAccount#openai_compliance_app_auth_logs}
	OpenaiComplianceAppAuthLogs *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppAuthLogs `field:"optional" json:"openaiComplianceAppAuthLogs" yaml:"openaiComplianceAppAuthLogs"`
	// Requests and responses for apps used in ChatGPT, such as MCP connectors, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Logs appear only when the corresponding activity occurs in the workspace. Requires the `chatgpt.enterprise.compliance_logs_platform.app_log.read` scope on the API key. Without it, this dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#openai_compliance_app_logs IntegrationOpenaiComplianceAccount#openai_compliance_app_logs}
	OpenaiComplianceAppLogs *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAppLogs `field:"optional" json:"openaiComplianceAppLogs" yaml:"openaiComplianceAppLogs"`
	// Workspace administration and configuration activity, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Requires the `chatgpt.enterprise.compliance_logs_platform.audit_log.read` scope on the API key. Without it, this dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#openai_compliance_audit_logs IntegrationOpenaiComplianceAccount#openai_compliance_audit_logs}
	OpenaiComplianceAuditLogs *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAuditLogs `field:"optional" json:"openaiComplianceAuditLogs" yaml:"openaiComplianceAuditLogs"`
	// User sign-in and authentication activity, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Requires the `chatgpt.enterprise.compliance_logs_platform.auth_log.read` scope on the API key. Without it, this dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#openai_compliance_auth_logs IntegrationOpenaiComplianceAccount#openai_compliance_auth_logs}
	OpenaiComplianceAuthLogs *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceAuthLogs `field:"optional" json:"openaiComplianceAuthLogs" yaml:"openaiComplianceAuthLogs"`
	// Codex activity, including prompts, model responses, and tool and MCP calls, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Logs appear only when the corresponding activity occurs in the workspace. Requires the `chatgpt.enterprise.compliance_logs_platform.codex_log.read` scope on the API key. Without it, this dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#openai_compliance_codex_logs IntegrationOpenaiComplianceAccount#openai_compliance_codex_logs}
	OpenaiComplianceCodexLogs *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceCodexLogs `field:"optional" json:"openaiComplianceCodexLogs" yaml:"openaiComplianceCodexLogs"`
	// Findings from Codex code scanning, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Produces data only for workspaces that run Codex code scanning. Requires the `chatgpt.enterprise.compliance_logs_platform.codex_security_log.read` scope on the API key. Without it, this dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#openai_compliance_codex_security_logs IntegrationOpenaiComplianceAccount#openai_compliance_codex_security_logs}
	OpenaiComplianceCodexSecurityLogs *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceCodexSecurityLogs `field:"optional" json:"openaiComplianceCodexSecurityLogs" yaml:"openaiComplianceCodexSecurityLogs"`
	// User and assistant messages in ChatGPT conversations, including message content, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Requires the `chatgpt.enterprise.compliance_logs_platform.conversation_message.read` scope on the API key. Without it, this dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_compliance_account#openai_compliance_conversation_messages IntegrationOpenaiComplianceAccount#openai_compliance_conversation_messages}
	OpenaiComplianceConversationMessages *IntegrationOpenaiComplianceAccountDataflowsOpenaiComplianceConversationMessages `field:"optional" json:"openaiComplianceConversationMessages" yaml:"openaiComplianceConversationMessages"`
}

