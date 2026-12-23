// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboardv2


type DashboardV2WidgetGroupDefinitionWidgetHostmapDefinitionRequest struct {
	// child block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#child DashboardV2#child}
	Child *DashboardV2WidgetGroupDefinitionWidgetHostmapDefinitionRequestChild `field:"optional" json:"child" yaml:"child"`
	// conditional_formats block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#conditional_formats DashboardV2#conditional_formats}
	ConditionalFormats interface{} `field:"optional" json:"conditionalFormats" yaml:"conditionalFormats"`
	// enrichment block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#enrichment DashboardV2#enrichment}
	Enrichment interface{} `field:"optional" json:"enrichment" yaml:"enrichment"`
	// fill block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#fill DashboardV2#fill}
	Fill *DashboardV2WidgetGroupDefinitionWidgetHostmapDefinitionRequestFill `field:"optional" json:"fill" yaml:"fill"`
	// Filter string for the entity set in tag format, such as `env:prod`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#filter DashboardV2#filter}
	Filter *string `field:"optional" json:"filter" yaml:"filter"`
	// group_by block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#group_by DashboardV2#group_by}
	GroupBy interface{} `field:"optional" json:"groupBy" yaml:"groupBy"`
	// Maximum number of rows to return from the DDSQL data-projection request.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#limit DashboardV2#limit}
	Limit *float64 `field:"optional" json:"limit" yaml:"limit"`
	// Infrastructure entity type to visualize. Valid values are `host`, `container`, `pod`, `cluster`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#node_type DashboardV2#node_type}
	NodeType *string `field:"optional" json:"nodeType" yaml:"nodeType"`
	// Whether to hide entities that have no group assignment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#no_group_hosts DashboardV2#no_group_hosts}
	NoGroupHosts interface{} `field:"optional" json:"noGroupHosts" yaml:"noGroupHosts"`
	// Whether to hide entities that have no enrichment data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#no_metric_hosts DashboardV2#no_metric_hosts}
	NoMetricHosts interface{} `field:"optional" json:"noMetricHosts" yaml:"noMetricHosts"`
	// projection block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#projection DashboardV2#projection}
	Projection *DashboardV2WidgetGroupDefinitionWidgetHostmapDefinitionRequestProjection `field:"optional" json:"projection" yaml:"projection"`
	// query block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#query DashboardV2#query}
	Query *DashboardV2WidgetGroupDefinitionWidgetHostmapDefinitionRequestQuery `field:"optional" json:"query" yaml:"query"`
	// Identifies an infrastructure-backed or DDSQL data-projection host map request. Valid values are `infrastructure_hostmap`, `data_projection`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#request_type DashboardV2#request_type}
	RequestType *string `field:"optional" json:"requestType" yaml:"requestType"`
	// size block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#size DashboardV2#size}
	Size *DashboardV2WidgetGroupDefinitionWidgetHostmapDefinitionRequestSize `field:"optional" json:"size" yaml:"size"`
	// style block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/dashboard_v2#style DashboardV2#style}
	Style *DashboardV2WidgetGroupDefinitionWidgetHostmapDefinitionRequestStyle `field:"optional" json:"style" yaml:"style"`
}

