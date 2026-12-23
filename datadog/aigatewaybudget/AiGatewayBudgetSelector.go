// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aigatewaybudget


type AiGatewayBudgetSelector struct {
	// Dimension to match: `user_id`, `team_id`, `model`, `provider`, or `tag:<key>` with a lowercase key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_budget#dim AiGatewayBudget#dim}
	Dim *string `field:"required" json:"dim" yaml:"dim"`
	// Whether each matched value gets its own budget instance.
	//
	// When `false`, spend is pooled across all matched values. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_budget#per_value AiGatewayBudget#per_value}
	PerValue interface{} `field:"optional" json:"perValue" yaml:"perValue"`
	// Values the dimension must have. Omit to match any value, including requests that don't have the dimension.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/ai_gateway_budget#values AiGatewayBudget#values}
	Values *[]*string `field:"optional" json:"values" yaml:"values"`
}

