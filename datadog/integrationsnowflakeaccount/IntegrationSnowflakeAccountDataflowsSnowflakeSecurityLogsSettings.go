// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationsnowflakeaccount


type IntegrationSnowflakeAccountDataflowsSnowflakeSecurityLogsSettings struct {
	// How often security logs are collected, in minutes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_snowflake_account#security_logs_interval_min IntegrationSnowflakeAccount#security_logs_interval_min}
	SecurityLogsIntervalMin *float64 `field:"optional" json:"securityLogsIntervalMin" yaml:"securityLogsIntervalMin"`
}

