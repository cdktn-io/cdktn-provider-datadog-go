// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationtemporalcloudopenmetricsaccount


type IntegrationTemporalCloudOpenmetricsAccountSettings struct {
	// When enabled, Datadog collects Temporal Cloud's [opt-in labels](https://docs.temporal.io/cloud/metrics/openmetrics/metrics-reference#opt-in-labels) (activity type, worker deployment name, and worker build ID) for more granularity on your existing metrics. Enabling them may increase metric collection latency.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_temporal_cloud_openmetrics_account#include_opt_in_labels IntegrationTemporalCloudOpenmetricsAccount#include_opt_in_labels}
	IncludeOptInLabels interface{} `field:"optional" json:"includeOptInLabels" yaml:"includeOptInLabels"`
	// Comma-separated list of Temporal Cloud namespaces to collect metrics for.
	//
	// An entry can use `*` as a wildcard. For example, `prod-*` matches every namespace starting with `prod-`. Empty or absent when metrics are collected for all namespaces.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_temporal_cloud_openmetrics_account#namespaces_to_include IntegrationTemporalCloudOpenmetricsAccount#namespaces_to_include}
	NamespacesToInclude *string `field:"optional" json:"namespacesToInclude" yaml:"namespacesToInclude"`
}

