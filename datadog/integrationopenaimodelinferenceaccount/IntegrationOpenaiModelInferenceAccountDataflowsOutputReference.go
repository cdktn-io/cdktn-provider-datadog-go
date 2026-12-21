// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaimodelinferenceaccount

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/integrationopenaimodelinferenceaccount/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationOpenaiModelInferenceAccountDataflowsOutputReference interface {
	cdktn.ComplexObject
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
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	OpenaiLlmCompletions() IntegrationOpenaiModelInferenceAccountDataflowsOpenaiLlmCompletionsOutputReference
	OpenaiLlmCompletionsInput() interface{}
	OpenaiProjectCloudCostData() IntegrationOpenaiModelInferenceAccountDataflowsOpenaiLlmCompletionsOutputReference
	OpenaiProjectCloudCostDataInput() interface{}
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
	PutOpenaiLlmCompletions(value *IntegrationOpenaiModelInferenceAccountDataflowsOpenaiLlmCompletions)
	PutOpenaiProjectCloudCostData(value *IntegrationOpenaiModelInferenceAccountDataflowsOpenaiProjectCloudCostData)
	ResetOpenaiLlmCompletions()
	ResetOpenaiProjectCloudCostData()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for IntegrationOpenaiModelInferenceAccountDataflowsOutputReference
type jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) OpenaiLlmCompletions() IntegrationOpenaiModelInferenceAccountDataflowsOpenaiLlmCompletionsOutputReference {
	var returns IntegrationOpenaiModelInferenceAccountDataflowsOpenaiLlmCompletionsOutputReference
	_jsii_.Get(
		j,
		"openaiLlmCompletions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) OpenaiLlmCompletionsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"openaiLlmCompletionsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) OpenaiProjectCloudCostData() IntegrationOpenaiModelInferenceAccountDataflowsOpenaiLlmCompletionsOutputReference {
	var returns IntegrationOpenaiModelInferenceAccountDataflowsOpenaiLlmCompletionsOutputReference
	_jsii_.Get(
		j,
		"openaiProjectCloudCostData",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) OpenaiProjectCloudCostDataInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"openaiProjectCloudCostDataInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewIntegrationOpenaiModelInferenceAccountDataflowsOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) IntegrationOpenaiModelInferenceAccountDataflowsOutputReference {
	_init_.Initialize()

	if err := validateNewIntegrationOpenaiModelInferenceAccountDataflowsOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationOpenaiModelInferenceAccount.IntegrationOpenaiModelInferenceAccountDataflowsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewIntegrationOpenaiModelInferenceAccountDataflowsOutputReference_Override(i IntegrationOpenaiModelInferenceAccountDataflowsOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationOpenaiModelInferenceAccount.IntegrationOpenaiModelInferenceAccountDataflowsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		i,
	)
}

func (j *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := i.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		i,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := i.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := i.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		i,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := i.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		i,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := i.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		i,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := i.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		i,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := i.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		i,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := i.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		i,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := i.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		i,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := i.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) PutOpenaiLlmCompletions(value *IntegrationOpenaiModelInferenceAccountDataflowsOpenaiLlmCompletions) {
	if err := i.validatePutOpenaiLlmCompletionsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putOpenaiLlmCompletions",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) PutOpenaiProjectCloudCostData(value *IntegrationOpenaiModelInferenceAccountDataflowsOpenaiProjectCloudCostData) {
	if err := i.validatePutOpenaiProjectCloudCostDataParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putOpenaiProjectCloudCostData",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) ResetOpenaiLlmCompletions() {
	_jsii_.InvokeVoid(
		i,
		"resetOpenaiLlmCompletions",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) ResetOpenaiProjectCloudCostData() {
	_jsii_.InvokeVoid(
		i,
		"resetOpenaiProjectCloudCostData",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := i.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		i,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationOpenaiModelInferenceAccountDataflowsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

