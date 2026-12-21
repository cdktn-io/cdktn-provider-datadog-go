// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationnebiuscloudaccount


type IntegrationNebiusCloudAccountSettings struct {
	// ID of the Nebius tenant being monitored.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_nebius_cloud_account#tenant_id IntegrationNebiusCloudAccount#tenant_id}
	TenantId *string `field:"required" json:"tenantId" yaml:"tenantId"`
	// Tags applied to all data collected from this Nebius Cloud account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_nebius_cloud_account#account_tags IntegrationNebiusCloudAccount#account_tags}
	AccountTags *[]*string `field:"optional" json:"accountTags" yaml:"accountTags"`
	// Metric collection settings configured on the Nebius Cloud integration account. Absent or empty when no filters are configured.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_nebius_cloud_account#metrics_config IntegrationNebiusCloudAccount#metrics_config}
	MetricsConfig *IntegrationNebiusCloudAccountSettingsMetricsConfig `field:"optional" json:"metricsConfig" yaml:"metricsConfig"`
}

