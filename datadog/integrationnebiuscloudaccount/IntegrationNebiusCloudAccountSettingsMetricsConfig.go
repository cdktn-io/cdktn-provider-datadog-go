// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationnebiuscloudaccount


type IntegrationNebiusCloudAccountSettingsMetricsConfig struct {
	// Tag-filter rules limiting metric collection to matching Kubernetes clusters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_nebius_cloud_account#cluster_filters IntegrationNebiusCloudAccount#cluster_filters}
	ClusterFilters *[]*string `field:"optional" json:"clusterFilters" yaml:"clusterFilters"`
}

