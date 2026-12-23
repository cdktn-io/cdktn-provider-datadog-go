// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationdatabricksaccount


type IntegrationDatabricksAccountSettings struct {
	// URL of the Databricks workspace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_databricks_account#workspace_url IntegrationDatabricksAccount#workspace_url}
	WorkspaceUrl *string `field:"required" json:"workspaceUrl" yaml:"workspaceUrl"`
	// ID of the SQL warehouse used to query the Databricks system tables.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_databricks_account#system_tables_sql_warehouse_id IntegrationDatabricksAccount#system_tables_sql_warehouse_id}
	SystemTablesSqlWarehouseId *string `field:"optional" json:"systemTablesSqlWarehouseId" yaml:"systemTablesSqlWarehouseId"`
}

