// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package teamsync


type TeamSyncSelectionStateExternalId struct {
	// The type of external identifier.
	//
	// For GitHub, `team` refers to a GitHub team and `organization` refers to a GitHub organization. For ServiceNow, `team` refers to a ServiceNow group and `organization` refers to a ServiceNow instance. Valid values are `team`, `organization`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/team_sync#type TeamSync#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The external identifier value from the source platform.
	//
	// For GitHub, this is the string representation of a GitHub organization ID or team ID. For ServiceNow, this is the instance name for `organization`, or `<instance_name>/<sys_id>` of the group for `team`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/team_sync#value TeamSync#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

