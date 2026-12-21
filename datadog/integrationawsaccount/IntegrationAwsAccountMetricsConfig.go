// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationawsaccount


type IntegrationAwsAccountMetricsConfig struct {
	// Enable EC2 automute for AWS metrics Defaults to `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_aws_account#automute_enabled IntegrationAwsAccount#automute_enabled}
	AutomuteEnabled interface{} `field:"optional" json:"automuteEnabled" yaml:"automuteEnabled"`
	// Enable CloudWatch alarms collection Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_aws_account#collect_cloudwatch_alarms IntegrationAwsAccount#collect_cloudwatch_alarms}
	CollectCloudwatchAlarms interface{} `field:"optional" json:"collectCloudwatchAlarms" yaml:"collectCloudwatchAlarms"`
	// Enable custom metrics collection Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_aws_account#collect_custom_metrics IntegrationAwsAccount#collect_custom_metrics}
	CollectCustomMetrics interface{} `field:"optional" json:"collectCustomMetrics" yaml:"collectCustomMetrics"`
	// Enable Service Quotas collection.
	//
	// Incurs CloudWatch `GetMetricData` charges on your AWS bill. Requires `resources_config.extended_collection` to be set to `true`, and the Datadog AWS integration role must allow `servicequotas:ListServices`, `servicequotas:ListServiceQuotas` and `servicequotas:ListRequestedServiceQuotaChangeHistory`. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_aws_account#collect_service_quotas IntegrationAwsAccount#collect_service_quotas}
	CollectServiceQuotas interface{} `field:"optional" json:"collectServiceQuotas" yaml:"collectServiceQuotas"`
	// Enable AWS metrics collection Defaults to `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_aws_account#enabled IntegrationAwsAccount#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// metric_name_filters block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_aws_account#metric_name_filters IntegrationAwsAccount#metric_name_filters}
	MetricNameFilters interface{} `field:"optional" json:"metricNameFilters" yaml:"metricNameFilters"`
	// namespace_filters block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_aws_account#namespace_filters IntegrationAwsAccount#namespace_filters}
	NamespaceFilters *IntegrationAwsAccountMetricsConfigNamespaceFilters `field:"optional" json:"namespaceFilters" yaml:"namespaceFilters"`
	// resource_type_tag_filters block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_aws_account#resource_type_tag_filters IntegrationAwsAccount#resource_type_tag_filters}
	ResourceTypeTagFilters interface{} `field:"optional" json:"resourceTypeTagFilters" yaml:"resourceTypeTagFilters"`
	// tag_filters block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_aws_account#tag_filters IntegrationAwsAccount#tag_filters}
	TagFilters interface{} `field:"optional" json:"tagFilters" yaml:"tagFilters"`
}

