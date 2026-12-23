// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package securityfindingsticketcreationrule


type SecurityFindingsTicketCreationRuleAction struct {
	// The maximum number of tickets the rule may create per day.
	//
	// If exceeded, one final ticket will be created, explaining the limit was hit and link back to the responsible rule. Value must be between 1 and 500.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_findings_ticket_creation_rule#max_tickets_per_day SecurityFindingsTicketCreationRule#max_tickets_per_day}
	MaxTicketsPerDay *float64 `field:"required" json:"maxTicketsPerDay" yaml:"maxTicketsPerDay"`
	// The UUID of the Datadog Work Management (formerly Case Management) project. Must be a valid UUID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_findings_ticket_creation_rule#project_id SecurityFindingsTicketCreationRule#project_id}
	ProjectId *string `field:"required" json:"projectId" yaml:"projectId"`
	// The ticketing system to create tickets in.
	//
	// `case_management` is Datadog Work Management, formerly called Case Management. Valid values are `jira`, `case_management`, `linear`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_findings_ticket_creation_rule#target SecurityFindingsTicketCreationRule#target}
	Target *string `field:"required" json:"target" yaml:"target"`
	// The UUID of the default assignee for created tickets. Must be a valid UUID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_findings_ticket_creation_rule#assignee_id SecurityFindingsTicketCreationRule#assignee_id}
	AssigneeId *string `field:"optional" json:"assigneeId" yaml:"assigneeId"`
	// A JSON-encoded object of target-specific fields for the ticket to create.
	//
	// For `target: jira`, the custom fields of the Jira issue. For the list of available fields, see the [Jira documentation](https://developer.atlassian.com/cloud/jira/platform/rest/v2/api-group-issues/#api-rest-api-2-issue-createmeta-projectidorkey-issuetypes-issuetypeid-get). For `target: linear`, the optional keys `linear_project_id` (string, the identifier of the Linear project the issue is created in) and `linear_label_ids` (array of strings, the identifiers of the Linear labels applied to the issue).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/security_findings_ticket_creation_rule#fields SecurityFindingsTicketCreationRule#fields}
	Fields *string `field:"optional" json:"fields" yaml:"fields"`
}

