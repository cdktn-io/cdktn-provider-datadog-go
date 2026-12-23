// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package githuboidcintakemapping


type GithubOidcIntakeMappingClaimMatchers struct {
	// Regular expression matched against the required `sub` claim of the GitHub Actions OIDC token.
	//
	// It must start with the literal `repo:<OWNER>/` prefix; the owner cannot be a regex. String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#sub GithubOidcIntakeMapping#sub}
	Sub *string `field:"required" json:"sub" yaml:"sub"`
	// Regular expression matched against the `actor` claim of the GitHub Actions OIDC token.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#actor GithubOidcIntakeMapping#actor}
	Actor *string `field:"optional" json:"actor" yaml:"actor"`
	// Regular expression matched against the `actor_id` claim of the GitHub Actions OIDC token.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#actor_id GithubOidcIntakeMapping#actor_id}
	ActorId *string `field:"optional" json:"actorId" yaml:"actorId"`
	// Regular expression matched against the `enterprise` claim of the GitHub Actions OIDC token.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#enterprise GithubOidcIntakeMapping#enterprise}
	Enterprise *string `field:"optional" json:"enterprise" yaml:"enterprise"`
	// Regular expression matched against the `enterprise_id` claim of the GitHub Actions OIDC token.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#enterprise_id GithubOidcIntakeMapping#enterprise_id}
	EnterpriseId *string `field:"optional" json:"enterpriseId" yaml:"enterpriseId"`
	// Regular expression matched against the `environment` claim of the GitHub Actions OIDC token.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#environment GithubOidcIntakeMapping#environment}
	Environment *string `field:"optional" json:"environment" yaml:"environment"`
	// Regular expression matched against the `event_name` claim of the GitHub Actions OIDC token.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#event_name GithubOidcIntakeMapping#event_name}
	EventName *string `field:"optional" json:"eventName" yaml:"eventName"`
	// Regular expression matched against the `job_workflow_ref` claim of the GitHub Actions OIDC token.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#job_workflow_ref GithubOidcIntakeMapping#job_workflow_ref}
	JobWorkflowRef *string `field:"optional" json:"jobWorkflowRef" yaml:"jobWorkflowRef"`
	// Regular expression matched against the `ref` claim of the GitHub Actions OIDC token.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#ref GithubOidcIntakeMapping#ref}
	Ref *string `field:"optional" json:"ref" yaml:"ref"`
	// Regular expression matched against the `ref_type` claim of the GitHub Actions OIDC token.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#ref_type GithubOidcIntakeMapping#ref_type}
	RefType *string `field:"optional" json:"refType" yaml:"refType"`
	// Regular expression matched against the `repository` claim of the GitHub Actions OIDC token.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#repository GithubOidcIntakeMapping#repository}
	Repository *string `field:"optional" json:"repository" yaml:"repository"`
	// Regular expression matched against the `repository_id` claim of the GitHub Actions OIDC token.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#repository_id GithubOidcIntakeMapping#repository_id}
	RepositoryId *string `field:"optional" json:"repositoryId" yaml:"repositoryId"`
	// Regular expression matched against the `repository_owner` claim of the GitHub Actions OIDC token.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#repository_owner GithubOidcIntakeMapping#repository_owner}
	RepositoryOwner *string `field:"optional" json:"repositoryOwner" yaml:"repositoryOwner"`
	// Regular expression matched against the `repository_owner_id` claim of the GitHub Actions OIDC token.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#repository_owner_id GithubOidcIntakeMapping#repository_owner_id}
	RepositoryOwnerId *string `field:"optional" json:"repositoryOwnerId" yaml:"repositoryOwnerId"`
	// Regular expression matched against the `repository_visibility` claim of the GitHub Actions OIDC token.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#repository_visibility GithubOidcIntakeMapping#repository_visibility}
	RepositoryVisibility *string `field:"optional" json:"repositoryVisibility" yaml:"repositoryVisibility"`
	// Regular expression matched against the `runner_environment` claim of the GitHub Actions OIDC token.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#runner_environment GithubOidcIntakeMapping#runner_environment}
	RunnerEnvironment *string `field:"optional" json:"runnerEnvironment" yaml:"runnerEnvironment"`
	// Regular expression matched against the `workflow` claim of the GitHub Actions OIDC token.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#workflow GithubOidcIntakeMapping#workflow}
	Workflow *string `field:"optional" json:"workflow" yaml:"workflow"`
	// Regular expression matched against the `workflow_ref` claim of the GitHub Actions OIDC token.
	//
	// String length must be at least 1.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.35.0/docs/resources/github_oidc_intake_mapping#workflow_ref GithubOidcIntakeMapping#workflow_ref}
	WorkflowRef *string `field:"optional" json:"workflowRef" yaml:"workflowRef"`
}

