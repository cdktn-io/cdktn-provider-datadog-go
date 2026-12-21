// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aigatewayprovider

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/aigatewayprovider/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AiGatewayProviderIntegrationConfigOutputReference interface {
	cdktn.ComplexObject
	BedrockRegion() *string
	SetBedrockRegion(val *string)
	BedrockRegionInput() *string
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
	FoundryProject() *string
	SetFoundryProject(val *string)
	FoundryProjectInput() *string
	FoundryResourceId() *string
	SetFoundryResourceId(val *string)
	FoundryResourceIdInput() *string
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	Location() *string
	SetLocation(val *string)
	LocationInput() *string
	ProjectId() *string
	SetProjectId(val *string)
	ProjectIdInput() *string
	SupportedOperations() *[]*string
	SetSupportedOperations(val *[]*string)
	SupportedOperationsInput() *[]*string
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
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
	ResetBedrockRegion()
	ResetFoundryProject()
	ResetFoundryResourceId()
	ResetLocation()
	ResetProjectId()
	ResetSupportedOperations()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for AiGatewayProviderIntegrationConfigOutputReference
type jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) BedrockRegion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"bedrockRegion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) BedrockRegionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"bedrockRegionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) FoundryProject() *string {
	var returns *string
	_jsii_.Get(
		j,
		"foundryProject",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) FoundryProjectInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"foundryProjectInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) FoundryResourceId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"foundryResourceId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) FoundryResourceIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"foundryResourceIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) Location() *string {
	var returns *string
	_jsii_.Get(
		j,
		"location",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) LocationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"locationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) ProjectId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"projectId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) ProjectIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"projectIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) SupportedOperations() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"supportedOperations",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) SupportedOperationsInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"supportedOperationsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewAiGatewayProviderIntegrationConfigOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) AiGatewayProviderIntegrationConfigOutputReference {
	_init_.Initialize()

	if err := validateNewAiGatewayProviderIntegrationConfigOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.aiGatewayProvider.AiGatewayProviderIntegrationConfigOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewAiGatewayProviderIntegrationConfigOutputReference_Override(a AiGatewayProviderIntegrationConfigOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.aiGatewayProvider.AiGatewayProviderIntegrationConfigOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		a,
	)
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference)SetBedrockRegion(val *string) {
	if err := j.validateSetBedrockRegionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"bedrockRegion",
		val,
	)
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference)SetFoundryProject(val *string) {
	if err := j.validateSetFoundryProjectParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"foundryProject",
		val,
	)
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference)SetFoundryResourceId(val *string) {
	if err := j.validateSetFoundryResourceIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"foundryResourceId",
		val,
	)
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference)SetLocation(val *string) {
	if err := j.validateSetLocationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"location",
		val,
	)
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference)SetProjectId(val *string) {
	if err := j.validateSetProjectIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"projectId",
		val,
	)
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference)SetSupportedOperations(val *[]*string) {
	if err := j.validateSetSupportedOperationsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"supportedOperations",
		val,
	)
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := a.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		a,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := a.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := a.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		a,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := a.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		a,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := a.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		a,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := a.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		a,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := a.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		a,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := a.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		a,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := a.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		a,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := a.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) ResetBedrockRegion() {
	_jsii_.InvokeVoid(
		a,
		"resetBedrockRegion",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) ResetFoundryProject() {
	_jsii_.InvokeVoid(
		a,
		"resetFoundryProject",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) ResetFoundryResourceId() {
	_jsii_.InvokeVoid(
		a,
		"resetFoundryResourceId",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) ResetLocation() {
	_jsii_.InvokeVoid(
		a,
		"resetLocation",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) ResetProjectId() {
	_jsii_.InvokeVoid(
		a,
		"resetProjectId",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) ResetSupportedOperations() {
	_jsii_.InvokeVoid(
		a,
		"resetSupportedOperations",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := a.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		a,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AiGatewayProviderIntegrationConfigOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

