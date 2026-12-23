// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationnebiuscloudaccount


type IntegrationNebiusCloudAccountDataflowsNebiusCloudLogs struct {
	// Whether Datadog collects logs. Absent when no service is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#enabled IntegrationNebiusCloudAccount#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Settings of the logs dataflow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#settings IntegrationNebiusCloudAccount#settings}
	Settings *IntegrationNebiusCloudAccountDataflowsNebiusCloudLogsSettings `field:"optional" json:"settings" yaml:"settings"`
}

