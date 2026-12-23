// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationtemporalcloudopenmetricsaccount


type IntegrationTemporalCloudOpenmetricsAccountAuthentication struct {
	// The bearer token authentication method configured on the account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/integration_temporal_cloud_openmetrics_account#temporal_cloud_open_metrics_integration_account_bearer_token_auth IntegrationTemporalCloudOpenmetricsAccount#temporal_cloud_open_metrics_integration_account_bearer_token_auth}
	TemporalCloudOpenMetricsIntegrationAccountBearerTokenAuth *IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuth `field:"optional" json:"temporalCloudOpenMetricsIntegrationAccountBearerTokenAuth" yaml:"temporalCloudOpenMetricsIntegrationAccountBearerTokenAuth"`
}

