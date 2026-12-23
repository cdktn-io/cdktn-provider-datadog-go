// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationawsaccount


type IntegrationAwsAccountMetricsConfigResourceTypeTagFilters struct {
	// The tag filter expression used when collecting metrics for the specified resource types.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_aws_account#expression IntegrationAwsAccount#expression}
	Expression *string `field:"required" json:"expression" yaml:"expression"`
	// Whether this filter applies to custom resources.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_aws_account#custom IntegrationAwsAccount#custom}
	Custom interface{} `field:"optional" json:"custom" yaml:"custom"`
	// The AWS resource types within `service` for which the tag filter expression is applied.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_aws_account#resource_types IntegrationAwsAccount#resource_types}
	ResourceTypes *[]*string `field:"optional" json:"resourceTypes" yaml:"resourceTypes"`
	// The AWS service for which the tag filter expression is applied.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_aws_account#service IntegrationAwsAccount#service}
	Service *string `field:"optional" json:"service" yaml:"service"`
}

