// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationchatgptenterpriseaccount


type IntegrationChatgptEnterpriseAccountDataflows struct {
	// Activity, token consumption, credits, and estimated usage costs across ChatGPT Chat, ChatGPT Work, and Codex, shown in Agent Console with breakdowns by product, model, and user where OpenAI provides them.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_chatgpt_enterprise_account#chatgpt_enterprise_agent_console IntegrationChatgptEnterpriseAccount#chatgpt_enterprise_agent_console}
	ChatgptEnterpriseAgentConsole *IntegrationChatgptEnterpriseAccountDataflowsChatgptEnterpriseAgentConsole `field:"optional" json:"chatgptEnterpriseAgentConsole" yaml:"chatgptEnterpriseAgentConsole"`
	// ChatGPT Enterprise costs from the OpenAI Costs API, which you can analyze in [Cloud Cost Management](https://docs.datadoghq.com/cloud_cost_management/). These costs are excluded from Cloud Cost Management spend-monitored billing. Reported costs are estimates, not final invoice amounts.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_chatgpt_enterprise_account#chatgpt_enterprise_cloud_cost_data IntegrationChatgptEnterpriseAccount#chatgpt_enterprise_cloud_cost_data}
	ChatgptEnterpriseCloudCostData *IntegrationChatgptEnterpriseAccountDataflowsChatgptEnterpriseCloudCostData `field:"optional" json:"chatgptEnterpriseCloudCostData" yaml:"chatgptEnterpriseCloudCostData"`
}

