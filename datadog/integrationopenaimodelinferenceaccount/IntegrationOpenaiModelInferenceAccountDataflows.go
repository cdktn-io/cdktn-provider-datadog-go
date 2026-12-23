// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaimodelinferenceaccount


type IntegrationOpenaiModelInferenceAccountDataflows struct {
	// Makes the key in `authentication` available to run evaluations in [LLM Observability](https://docs.datadoghq.com/llm_observability/).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_model_inference_account#openai_llm_completions IntegrationOpenaiModelInferenceAccount#openai_llm_completions}
	OpenaiLlmCompletions *IntegrationOpenaiModelInferenceAccountDataflowsOpenaiLlmCompletions `field:"optional" json:"openaiLlmCompletions" yaml:"openaiLlmCompletions"`
	// Costs of the OpenAI project that owns the key in `authentication`. Analyze these costs in [Cloud Cost Management](https://docs.datadoghq.com/cloud_cost_management/).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_openai_model_inference_account#openai_project_cloud_cost_data IntegrationOpenaiModelInferenceAccount#openai_project_cloud_cost_data}
	OpenaiProjectCloudCostData *IntegrationOpenaiModelInferenceAccountDataflowsOpenaiProjectCloudCostData `field:"optional" json:"openaiProjectCloudCostData" yaml:"openaiProjectCloudCostData"`
}

