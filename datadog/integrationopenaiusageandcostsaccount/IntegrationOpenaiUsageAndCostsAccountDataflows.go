// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaiusageandcostsaccount


type IntegrationOpenaiUsageAndCostsAccountDataflows struct {
	// OpenAI organization costs, which you can analyze in [Cloud Cost Management](https://docs.datadoghq.com/cloud_cost_management/). See [collected data](https://docs.datadoghq.com/cloud_cost_management/saas_costs/?tab=openai#data-collected) for what is included.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_openai_usage_and_costs_account#openai_cloud_cost_data IntegrationOpenaiUsageAndCostsAccount#openai_cloud_cost_data}
	OpenaiCloudCostData *IntegrationOpenaiUsageAndCostsAccountDataflowsOpenaiCloudCostData `field:"optional" json:"openaiCloudCostData" yaml:"openaiCloudCostData"`
}

