// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package derivedmetric


type DerivedMetricDefinition struct {
	// The formula that combines the queries into the value of the derived metric.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/derived_metric#formula DerivedMetric#formula}
	Formula *string `field:"required" json:"formula" yaml:"formula"`
	// The list of queries referenced by the formula.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/derived_metric#queries DerivedMetric#queries}
	Queries interface{} `field:"required" json:"queries" yaml:"queries"`
}

