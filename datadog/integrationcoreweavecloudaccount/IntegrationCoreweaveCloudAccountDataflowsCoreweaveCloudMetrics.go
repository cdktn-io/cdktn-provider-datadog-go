// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationcoreweavecloudaccount


type IntegrationCoreweaveCloudAccountDataflowsCoreweaveCloudMetrics struct {
	// Whether Datadog collects this data.
	//
	// Absent when the dataflow has never been configured, in which case the documented default applies.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_coreweave_cloud_account#enabled IntegrationCoreweaveCloudAccount#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
}

