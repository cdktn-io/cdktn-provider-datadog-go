// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationdatabricksaccount


type IntegrationDatabricksAccountDataflowsDatabricksCloudCostMetricsSettings struct {
	// Whether cost data is collected for every workspace in the Databricks account rather than this workspace only.
	//
	// This takes effect across the Databricks account: if any one workspace enables it, Datadog collects cost data for all of them regardless of their individual settings, and every covered workspace incurs Cloud Cost Management charges.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_databricks_account#ccm_collect_all_workspaces IntegrationDatabricksAccount#ccm_collect_all_workspaces}
	CcmCollectAllWorkspaces interface{} `field:"optional" json:"ccmCollectAllWorkspaces" yaml:"ccmCollectAllWorkspaces"`
}

