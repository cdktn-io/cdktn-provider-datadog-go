// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationnebiuscloudaccount


type IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollection struct {
	// Whether Datadog collects this data. Absent when the dataflow has never been configured.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_nebius_cloud_account#enabled IntegrationNebiusCloudAccount#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Settings of the Cloud Cost Management dataflow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/integration_nebius_cloud_account#settings IntegrationNebiusCloudAccount#settings}
	Settings *IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettings `field:"optional" json:"settings" yaml:"settings"`
}

