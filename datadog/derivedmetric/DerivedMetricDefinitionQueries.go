// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package derivedmetric


type DerivedMetricDefinitionQueries struct {
	// The data source that the query is run against.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/derived_metric#data_source DerivedMetric#data_source}
	DataSource *string `field:"required" json:"dataSource" yaml:"dataSource"`
	// The name used to reference this query from the formula.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/derived_metric#name DerivedMetric#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The query string executed against the data source.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/derived_metric#query DerivedMetric#query}
	Query *string `field:"required" json:"query" yaml:"query"`
}

