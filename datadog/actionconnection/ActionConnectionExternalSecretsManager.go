// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionconnection


type ActionConnectionExternalSecretsManager struct {
	// ID of an AWS connection in the same organization used to retrieve secrets.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#connection_id ActionConnection#connection_id}
	ConnectionId *string `field:"required" json:"connectionId" yaml:"connectionId"`
	// AWS region containing the secrets. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/action_connection#region ActionConnection#region}
	Region *string `field:"required" json:"region" yaml:"region"`
}

