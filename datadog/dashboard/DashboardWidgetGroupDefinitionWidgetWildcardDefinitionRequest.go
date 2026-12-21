// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard


type DashboardWidgetGroupDefinitionWidgetWildcardDefinitionRequest struct {
	// histogram_request block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#histogram_request Dashboard#histogram_request}
	HistogramRequest *DashboardWidgetGroupDefinitionWidgetWildcardDefinitionRequestHistogramRequest `field:"optional" json:"histogramRequest" yaml:"histogramRequest"`
	// liststream_request block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#liststream_request Dashboard#liststream_request}
	ListstreamRequest *DashboardWidgetGroupDefinitionWidgetWildcardDefinitionRequestListstreamRequest `field:"optional" json:"liststreamRequest" yaml:"liststreamRequest"`
	// timeseries_request block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#timeseries_request Dashboard#timeseries_request}
	TimeseriesRequest *DashboardWidgetGroupDefinitionWidgetWildcardDefinitionRequestTimeseriesRequest `field:"optional" json:"timeseriesRequest" yaml:"timeseriesRequest"`
	// treemap_request block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/dashboard#treemap_request Dashboard#treemap_request}
	TreemapRequest *DashboardWidgetGroupDefinitionWidgetWildcardDefinitionRequestTreemapRequest `field:"optional" json:"treemapRequest" yaml:"treemapRequest"`
}

