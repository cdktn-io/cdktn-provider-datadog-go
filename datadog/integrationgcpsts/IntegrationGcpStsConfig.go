// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationgcpsts

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationGcpStsConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// Your service account email address.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_gcp_sts#client_email IntegrationGcpSts#client_email}
	ClientEmail *string `field:"required" json:"clientEmail" yaml:"clientEmail"`
	// Tags to be associated with GCP metrics and service checks from your account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_gcp_sts#account_tags IntegrationGcpSts#account_tags}
	AccountTags *[]*string `field:"optional" json:"accountTags" yaml:"accountTags"`
	// Silence monitors for expected GCE instance shutdowns.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_gcp_sts#automute IntegrationGcpSts#automute}
	Automute interface{} `field:"optional" json:"automute" yaml:"automute"`
	// List of filters to limit the Cloud Run revisions that are pulled into Datadog by using tags.
	//
	// Only Cloud Run revision resources that apply to specified filters are imported into Datadog.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_gcp_sts#cloud_run_revision_filters IntegrationGcpSts#cloud_run_revision_filters}
	CloudRunRevisionFilters *[]*string `field:"optional" json:"cloudRunRevisionFilters" yaml:"cloudRunRevisionFilters"`
	// List of filters to limit the VM instances that are pulled into Datadog by using tags.
	//
	// Only VM instance resources that apply to specified filters are imported into Datadog.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_gcp_sts#host_filters IntegrationGcpSts#host_filters}
	HostFilters *[]*string `field:"optional" json:"hostFilters" yaml:"hostFilters"`
	// Whether Datadog collects cloud security posture management resources from your GCP project.
	//
	// If enabled, requires `resource_collection_enabled` or `is_org_folder_resource_collection_enabled` to also be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_gcp_sts#is_cspm_enabled IntegrationGcpSts#is_cspm_enabled}
	IsCspmEnabled interface{} `field:"optional" json:"isCspmEnabled" yaml:"isCspmEnabled"`
	// When enabled, Datadog collects metrics where location is explicitly stated as 'global' or where location information cannot be deduced from GCP.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_gcp_sts#is_global_location_enabled IntegrationGcpSts#is_global_location_enabled}
	IsGlobalLocationEnabled interface{} `field:"optional" json:"isGlobalLocationEnabled" yaml:"isGlobalLocationEnabled"`
	// When enabled, Datadog scans for organization and folder-level resources under the organization the Service Account lives in.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_gcp_sts#is_org_folder_resource_collection_enabled IntegrationGcpSts#is_org_folder_resource_collection_enabled}
	IsOrgFolderResourceCollectionEnabled interface{} `field:"optional" json:"isOrgFolderResourceCollectionEnabled" yaml:"isOrgFolderResourceCollectionEnabled"`
	// When enabled, Datadog includes the `X-Goog-User-Project` header to attribute Google Cloud billing and quota usage to the monitored project instead of the default service account project.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_gcp_sts#is_per_project_quota_enabled IntegrationGcpSts#is_per_project_quota_enabled}
	IsPerProjectQuotaEnabled interface{} `field:"optional" json:"isPerProjectQuotaEnabled" yaml:"isPerProjectQuotaEnabled"`
	// When enabled, Datadog scans for all resource change data in your Google Cloud environment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_gcp_sts#is_resource_change_collection_enabled IntegrationGcpSts#is_resource_change_collection_enabled}
	IsResourceChangeCollectionEnabled interface{} `field:"optional" json:"isResourceChangeCollectionEnabled" yaml:"isResourceChangeCollectionEnabled"`
	// When enabled, Datadog will attempt to collect Security Command Center Findings.
	//
	// Note: This requires additional permissions on the service account. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_gcp_sts#is_security_command_center_enabled IntegrationGcpSts#is_security_command_center_enabled}
	IsSecurityCommandCenterEnabled interface{} `field:"optional" json:"isSecurityCommandCenterEnabled" yaml:"isSecurityCommandCenterEnabled"`
	// Configurations for GCP metric namespaces.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_gcp_sts#metric_namespace_configs IntegrationGcpSts#metric_namespace_configs}
	MetricNamespaceConfigs interface{} `field:"optional" json:"metricNamespaceConfigs" yaml:"metricNamespaceConfigs"`
	// Configurations for GCP monitored resources. Only monitored resources that apply to specified filters are imported into Datadog.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_gcp_sts#monitored_resource_configs IntegrationGcpSts#monitored_resource_configs}
	MonitoredResourceConfigs interface{} `field:"optional" json:"monitoredResourceConfigs" yaml:"monitoredResourceConfigs"`
	// Configurations that limit which GCP projects Datadog monitors, out of the projects this service account can access.
	//
	// Each `type` (`project_id` or `project_label`) can have at most one configuration. `filters` support the `*` and `?` wildcards, and a leading `!` makes a filter an exclusion. For `project_label`, each filter is a label in the form `key:value`. A project is monitored only if it passes the filters of every configured type. By default, Datadog monitors every project the service account can access. Omit this field to keep the current filters, or set it to `[]` to remove them.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_gcp_sts#project_filter_configs IntegrationGcpSts#project_filter_configs}
	ProjectFilterConfigs interface{} `field:"optional" json:"projectFilterConfigs" yaml:"projectFilterConfigs"`
	// Configurations for GCP location filtering, such as region, multi-region, or zone.
	//
	// Only monitored resources that match the specified regions are imported into Datadog. By default, Datadog collects from all locations.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_gcp_sts#region_filter_configs IntegrationGcpSts#region_filter_configs}
	RegionFilterConfigs *[]*string `field:"optional" json:"regionFilterConfigs" yaml:"regionFilterConfigs"`
	// When enabled, Datadog scans for all project-level resources in your GCP environment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_gcp_sts#resource_collection_enabled IntegrationGcpSts#resource_collection_enabled}
	ResourceCollectionEnabled interface{} `field:"optional" json:"resourceCollectionEnabled" yaml:"resourceCollectionEnabled"`
}

