// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetSplitGraphDefinitionSourceWidgetDefinitionScatterplotDefinitionRequestScatterplotTableQueryUserJourneyQuerySearch struct {
	// Expression describing the journey between nodes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#expression Dashboard#expression}
	Expression *string `field:"required" json:"expression" yaml:"expression"`
	// JSON object mapping journey node names to Product Analytics base queries.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#node_objects Dashboard#node_objects}
	NodeObjects *string `field:"required" json:"nodeObjects" yaml:"nodeObjects"`
	// filters block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#filters Dashboard#filters}
	Filters *DashboardWidgetSplitGraphDefinitionSourceWidgetDefinitionScatterplotDefinitionRequestScatterplotTableQueryUserJourneyQuerySearchFilters `field:"optional" json:"filters" yaml:"filters"`
	// join_keys block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#join_keys Dashboard#join_keys}
	JoinKeys *DashboardWidgetSplitGraphDefinitionSourceWidgetDefinitionScatterplotDefinitionRequestScatterplotTableQueryUserJourneyQuerySearchJoinKeys `field:"optional" json:"joinKeys" yaml:"joinKeys"`
	// JSON object mapping journey step names to display aliases.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard#step_aliases Dashboard#step_aliases}
	StepAliases *string `field:"optional" json:"stepAliases" yaml:"stepAliases"`
}

