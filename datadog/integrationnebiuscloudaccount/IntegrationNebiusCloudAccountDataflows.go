// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationnebiuscloudaccount


type IntegrationNebiusCloudAccountDataflows struct {
	// Cloud cost data read from a Nebius Object Storage bucket export and used by [Cloud Cost Management](https://docs.datadoghq.com/cloud_cost_management/). Requires a bucket holding your cost export and a Nebius access key pair that can read it; without both this dataflow collects no data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#nebius_cloud_cost_collection IntegrationNebiusCloudAccount#nebius_cloud_cost_collection}
	NebiusCloudCostCollection *IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollection `field:"optional" json:"nebiusCloudCostCollection" yaml:"nebiusCloudCostCollection"`
	// Logs from your Nebius tenant: Kubernetes control plane and audit logs, tenant-level audit events, compute serial console logs, cloud apps and AI inference logs, PostgreSQL logs, and MLflow logs, collected from the services named in `settings.enabled_services`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#nebius_cloud_logs IntegrationNebiusCloudAccount#nebius_cloud_logs}
	NebiusCloudLogs *IntegrationNebiusCloudAccountDataflowsNebiusCloudLogs `field:"optional" json:"nebiusCloudLogs" yaml:"nebiusCloudLogs"`
	// Metadata about resources in your Nebius tenant, such as compute instances and Kubernetes clusters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#nebius_cloud_resources IntegrationNebiusCloudAccount#nebius_cloud_resources}
	NebiusCloudResources *IntegrationNebiusCloudAccountDataflowsNebiusCloudResources `field:"optional" json:"nebiusCloudResources" yaml:"nebiusCloudResources"`
	// Usage metrics tracked against your Nebius service quotas, such as `nebius_cloud.servicequota.percentage_used` and `nebius_cloud.servicequota.limit`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#nebius_cloud_service_quota_collection IntegrationNebiusCloudAccount#nebius_cloud_service_quota_collection}
	NebiusCloudServiceQuotaCollection *IntegrationNebiusCloudAccountDataflowsNebiusCloudServiceQuotaCollection `field:"optional" json:"nebiusCloudServiceQuotaCollection" yaml:"nebiusCloudServiceQuotaCollection"`
}

