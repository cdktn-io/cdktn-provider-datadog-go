// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionconnection


type ActionConnectionGcpServiceAccountServiceAccountEmailAwsSecretsManager struct {
	// Name or ARN of the secret. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#secret_id ActionConnection#secret_id}
	SecretId *string `field:"required" json:"secretId" yaml:"secretId"`
	// Top-level JSON key to extract. Omit to use the entire secret string.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#key ActionConnection#key}
	Key *string `field:"optional" json:"key" yaml:"key"`
	// Secret version ID. Can't be used with `version_stage`. If neither is set, the current version is used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#version_id ActionConnection#version_id}
	VersionId *string `field:"optional" json:"versionId" yaml:"versionId"`
	// Secret version staging label. Can't be used with `version_id`. If neither is set, the current version is used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#version_stage ActionConnection#version_stage}
	VersionStage *string `field:"optional" json:"versionStage" yaml:"versionStage"`
}

