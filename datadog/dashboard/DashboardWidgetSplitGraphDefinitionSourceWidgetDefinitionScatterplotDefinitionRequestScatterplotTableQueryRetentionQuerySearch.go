// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetSplitGraphDefinitionSourceWidgetDefinitionScatterplotDefinitionRequestScatterplotTableQueryRetentionQuerySearch struct {
	// cohort_criteria block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#cohort_criteria Dashboard#cohort_criteria}
	CohortCriteria *DashboardWidgetSplitGraphDefinitionSourceWidgetDefinitionScatterplotDefinitionRequestScatterplotTableQueryRetentionQuerySearchCohortCriteria `field:"required" json:"cohortCriteria" yaml:"cohortCriteria"`
	// Entity tracked for retention. Valid values are `@usr.id`, `@account.id`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#retention_entity Dashboard#retention_entity}
	RetentionEntity *string `field:"required" json:"retentionEntity" yaml:"retentionEntity"`
	// Condition for counting an entity as returned. Valid values are `conversion_on`, `conversion_on_or_after`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#return_condition Dashboard#return_condition}
	ReturnCondition *string `field:"required" json:"returnCondition" yaml:"returnCondition"`
	// filters block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#filters Dashboard#filters}
	Filters *DashboardWidgetSplitGraphDefinitionSourceWidgetDefinitionScatterplotDefinitionRequestScatterplotTableQueryRetentionQuerySearchFilters `field:"optional" json:"filters" yaml:"filters"`
	// return_criteria block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#return_criteria Dashboard#return_criteria}
	ReturnCriteria *DashboardWidgetSplitGraphDefinitionSourceWidgetDefinitionScatterplotDefinitionRequestScatterplotTableQueryRetentionQuerySearchReturnCriteria `field:"optional" json:"returnCriteria" yaml:"returnCriteria"`
}

