// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaicodexaccount


type IntegrationOpenaiCodexAccountDataflows struct {
	// A daily per-engineer engagement signal that [AI Impact](https://docs.datadoghq.com/delivery_performance/ai_impact/) uses to attribute AI-assisted pull requests.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_openai_codex_account#openai_codex_dora IntegrationOpenaiCodexAccount#openai_codex_dora}
	OpenaiCodexDora *IntegrationOpenaiCodexAccountDataflowsOpenaiCodexDora `field:"optional" json:"openaiCodexDora" yaml:"openaiCodexDora"`
	// Hourly turn-level metrics from the OpenAI Compliance Logs Platform, including turn and session identity, Work Insights classification, token usage, credits, estimated cost, duration, and activity for skills, plugins, and artifacts.
	//
	// Turn cost is a provider estimate and can differ from invoiced charges. Requires the `chatgpt.enterprise.compliance_logs_platform.workspace_analytics.read` scope on the key in `authentication`. Without this scope, the dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_openai_codex_account#openai_codex_turn_metrics IntegrationOpenaiCodexAccount#openai_codex_turn_metrics}
	OpenaiCodexTurnMetrics *IntegrationOpenaiCodexAccountDataflowsOpenaiCodexTurnMetrics `field:"optional" json:"openaiCodexTurnMetrics" yaml:"openaiCodexTurnMetrics"`
}

