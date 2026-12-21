// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package githuboidcintakemapping

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/githuboidcintakemapping/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type GithubOidcIntakeMappingClaimMatchersOutputReference interface {
	cdktn.ComplexObject
	Actor() *string
	SetActor(val *string)
	ActorId() *string
	SetActorId(val *string)
	ActorIdInput() *string
	ActorInput() *string
	// the index of the complex object in a list.
	// Experimental.
	ComplexObjectIndex() interface{}
	// Experimental.
	SetComplexObjectIndex(val interface{})
	// set to true if this item is from inside a set and needs tolist() for accessing it set to "0" for single list items.
	// Experimental.
	ComplexObjectIsFromSet() *bool
	// Experimental.
	SetComplexObjectIsFromSet(val *bool)
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	Enterprise() *string
	SetEnterprise(val *string)
	EnterpriseId() *string
	SetEnterpriseId(val *string)
	EnterpriseIdInput() *string
	EnterpriseInput() *string
	Environment() *string
	SetEnvironment(val *string)
	EnvironmentInput() *string
	EventName() *string
	SetEventName(val *string)
	EventNameInput() *string
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	JobWorkflowRef() *string
	SetJobWorkflowRef(val *string)
	JobWorkflowRefInput() *string
	Ref() *string
	SetRef(val *string)
	RefInput() *string
	RefType() *string
	SetRefType(val *string)
	RefTypeInput() *string
	Repository() *string
	SetRepository(val *string)
	RepositoryId() *string
	SetRepositoryId(val *string)
	RepositoryIdInput() *string
	RepositoryInput() *string
	RepositoryOwner() *string
	SetRepositoryOwner(val *string)
	RepositoryOwnerId() *string
	SetRepositoryOwnerId(val *string)
	RepositoryOwnerIdInput() *string
	RepositoryOwnerInput() *string
	RepositoryVisibility() *string
	SetRepositoryVisibility(val *string)
	RepositoryVisibilityInput() *string
	RunnerEnvironment() *string
	SetRunnerEnvironment(val *string)
	RunnerEnvironmentInput() *string
	Sub() *string
	SetSub(val *string)
	SubInput() *string
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	Workflow() *string
	SetWorkflow(val *string)
	WorkflowInput() *string
	WorkflowRef() *string
	SetWorkflowRef(val *string)
	WorkflowRefInput() *string
	// Experimental.
	ComputeFqn() *string
	// Experimental.
	GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{}
	// Experimental.
	GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable
	// Experimental.
	GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool
	// Experimental.
	GetListAttribute(terraformAttribute *string) *[]*string
	// Experimental.
	GetNumberAttribute(terraformAttribute *string) *float64
	// Experimental.
	GetNumberListAttribute(terraformAttribute *string) *[]*float64
	// Experimental.
	GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64
	// Experimental.
	GetStringAttribute(terraformAttribute *string) *string
	// Experimental.
	GetStringMapAttribute(terraformAttribute *string) *map[string]*string
	// Experimental.
	InterpolationAsList() cdktn.IResolvable
	// Experimental.
	InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable
	ResetActor()
	ResetActorId()
	ResetEnterprise()
	ResetEnterpriseId()
	ResetEnvironment()
	ResetEventName()
	ResetJobWorkflowRef()
	ResetRef()
	ResetRefType()
	ResetRepository()
	ResetRepositoryId()
	ResetRepositoryOwner()
	ResetRepositoryOwnerId()
	ResetRepositoryVisibility()
	ResetRunnerEnvironment()
	ResetWorkflow()
	ResetWorkflowRef()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for GithubOidcIntakeMappingClaimMatchersOutputReference
type jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) Actor() *string {
	var returns *string
	_jsii_.Get(
		j,
		"actor",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ActorId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"actorId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ActorIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"actorIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ActorInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"actorInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) Enterprise() *string {
	var returns *string
	_jsii_.Get(
		j,
		"enterprise",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) EnterpriseId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"enterpriseId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) EnterpriseIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"enterpriseIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) EnterpriseInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"enterpriseInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) Environment() *string {
	var returns *string
	_jsii_.Get(
		j,
		"environment",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) EnvironmentInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"environmentInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) EventName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"eventName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) EventNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"eventNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) JobWorkflowRef() *string {
	var returns *string
	_jsii_.Get(
		j,
		"jobWorkflowRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) JobWorkflowRefInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"jobWorkflowRefInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) Ref() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ref",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) RefInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"refInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) RefType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"refType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) RefTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"refTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) Repository() *string {
	var returns *string
	_jsii_.Get(
		j,
		"repository",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) RepositoryId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"repositoryId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) RepositoryIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"repositoryIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) RepositoryInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"repositoryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) RepositoryOwner() *string {
	var returns *string
	_jsii_.Get(
		j,
		"repositoryOwner",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) RepositoryOwnerId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"repositoryOwnerId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) RepositoryOwnerIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"repositoryOwnerIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) RepositoryOwnerInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"repositoryOwnerInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) RepositoryVisibility() *string {
	var returns *string
	_jsii_.Get(
		j,
		"repositoryVisibility",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) RepositoryVisibilityInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"repositoryVisibilityInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) RunnerEnvironment() *string {
	var returns *string
	_jsii_.Get(
		j,
		"runnerEnvironment",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) RunnerEnvironmentInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"runnerEnvironmentInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) Sub() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sub",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) SubInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"subInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) Workflow() *string {
	var returns *string
	_jsii_.Get(
		j,
		"workflow",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) WorkflowInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"workflowInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) WorkflowRef() *string {
	var returns *string
	_jsii_.Get(
		j,
		"workflowRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) WorkflowRefInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"workflowRefInput",
		&returns,
	)
	return returns
}


func NewGithubOidcIntakeMappingClaimMatchersOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) GithubOidcIntakeMappingClaimMatchersOutputReference {
	_init_.Initialize()

	if err := validateNewGithubOidcIntakeMappingClaimMatchersOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.githubOidcIntakeMapping.GithubOidcIntakeMappingClaimMatchersOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewGithubOidcIntakeMappingClaimMatchersOutputReference_Override(g GithubOidcIntakeMappingClaimMatchersOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.githubOidcIntakeMapping.GithubOidcIntakeMappingClaimMatchersOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		g,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetActor(val *string) {
	if err := j.validateSetActorParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"actor",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetActorId(val *string) {
	if err := j.validateSetActorIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"actorId",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetEnterprise(val *string) {
	if err := j.validateSetEnterpriseParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"enterprise",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetEnterpriseId(val *string) {
	if err := j.validateSetEnterpriseIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"enterpriseId",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetEnvironment(val *string) {
	if err := j.validateSetEnvironmentParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"environment",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetEventName(val *string) {
	if err := j.validateSetEventNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"eventName",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetJobWorkflowRef(val *string) {
	if err := j.validateSetJobWorkflowRefParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"jobWorkflowRef",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetRef(val *string) {
	if err := j.validateSetRefParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"ref",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetRefType(val *string) {
	if err := j.validateSetRefTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"refType",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetRepository(val *string) {
	if err := j.validateSetRepositoryParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"repository",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetRepositoryId(val *string) {
	if err := j.validateSetRepositoryIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"repositoryId",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetRepositoryOwner(val *string) {
	if err := j.validateSetRepositoryOwnerParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"repositoryOwner",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetRepositoryOwnerId(val *string) {
	if err := j.validateSetRepositoryOwnerIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"repositoryOwnerId",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetRepositoryVisibility(val *string) {
	if err := j.validateSetRepositoryVisibilityParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"repositoryVisibility",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetRunnerEnvironment(val *string) {
	if err := j.validateSetRunnerEnvironmentParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"runnerEnvironment",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetSub(val *string) {
	if err := j.validateSetSubParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"sub",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetWorkflow(val *string) {
	if err := j.validateSetWorkflowParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"workflow",
		val,
	)
}

func (j *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference)SetWorkflowRef(val *string) {
	if err := j.validateSetWorkflowRefParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"workflowRef",
		val,
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		g,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := g.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		g,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := g.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		g,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := g.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		g,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := g.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		g,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := g.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		g,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := g.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		g,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := g.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		g,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := g.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		g,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := g.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		g,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		g,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := g.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		g,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ResetActor() {
	_jsii_.InvokeVoid(
		g,
		"resetActor",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ResetActorId() {
	_jsii_.InvokeVoid(
		g,
		"resetActorId",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ResetEnterprise() {
	_jsii_.InvokeVoid(
		g,
		"resetEnterprise",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ResetEnterpriseId() {
	_jsii_.InvokeVoid(
		g,
		"resetEnterpriseId",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ResetEnvironment() {
	_jsii_.InvokeVoid(
		g,
		"resetEnvironment",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ResetEventName() {
	_jsii_.InvokeVoid(
		g,
		"resetEventName",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ResetJobWorkflowRef() {
	_jsii_.InvokeVoid(
		g,
		"resetJobWorkflowRef",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ResetRef() {
	_jsii_.InvokeVoid(
		g,
		"resetRef",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ResetRefType() {
	_jsii_.InvokeVoid(
		g,
		"resetRefType",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ResetRepository() {
	_jsii_.InvokeVoid(
		g,
		"resetRepository",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ResetRepositoryId() {
	_jsii_.InvokeVoid(
		g,
		"resetRepositoryId",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ResetRepositoryOwner() {
	_jsii_.InvokeVoid(
		g,
		"resetRepositoryOwner",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ResetRepositoryOwnerId() {
	_jsii_.InvokeVoid(
		g,
		"resetRepositoryOwnerId",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ResetRepositoryVisibility() {
	_jsii_.InvokeVoid(
		g,
		"resetRepositoryVisibility",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ResetRunnerEnvironment() {
	_jsii_.InvokeVoid(
		g,
		"resetRunnerEnvironment",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ResetWorkflow() {
	_jsii_.InvokeVoid(
		g,
		"resetWorkflow",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ResetWorkflowRef() {
	_jsii_.InvokeVoid(
		g,
		"resetWorkflowRef",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := g.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		g,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GithubOidcIntakeMappingClaimMatchersOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		g,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

