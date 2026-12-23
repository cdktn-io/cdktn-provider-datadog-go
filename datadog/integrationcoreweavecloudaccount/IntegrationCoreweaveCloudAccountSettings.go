// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationcoreweavecloudaccount


type IntegrationCoreweaveCloudAccountSettings struct {
	// Tags added to all data collected from this CoreWeave account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_coreweave_cloud_account#account_tags IntegrationCoreweaveCloudAccount#account_tags}
	AccountTags *[]*string `field:"optional" json:"accountTags" yaml:"accountTags"`
	// Tag-filter rules limiting metric collection to matching clusters. Absent when no filters are configured.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_coreweave_cloud_account#cluster_filters IntegrationCoreweaveCloudAccount#cluster_filters}
	ClusterFilters *[]*string `field:"optional" json:"clusterFilters" yaml:"clusterFilters"`
}

