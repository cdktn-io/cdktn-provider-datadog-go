// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationanthropicusageandcostsaccount


type IntegrationAnthropicUsageAndCostsAccountDataflows struct {
	// Anthropic costs by model, workspace, and service tier, in [Cloud Cost Management](https://docs.datadoghq.com/cloud_cost_management/). Requires Cloud Cost Management on your Datadog organization. Without it, this dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_anthropic_usage_and_costs_account#anthropic_cloud_cost_metrics IntegrationAnthropicUsageAndCostsAccount#anthropic_cloud_cost_metrics}
	AnthropicCloudCostMetrics *IntegrationAnthropicUsageAndCostsAccountDataflowsAnthropicCloudCostMetrics `field:"optional" json:"anthropicCloudCostMetrics" yaml:"anthropicCloudCostMetrics"`
}

