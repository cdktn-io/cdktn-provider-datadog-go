// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationnebiuscloudaccount


type IntegrationNebiusCloudAccountDataflowsNebiusCloudLogsSettings struct {
	// Nebius log integrations collected, such as `nebius-cloud-compute` and `default`. Absent when no service is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_nebius_cloud_account#enabled_services IntegrationNebiusCloudAccount#enabled_services}
	EnabledServices *[]*string `field:"optional" json:"enabledServices" yaml:"enabledServices"`
}

