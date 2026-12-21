// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationchatgptenterpriseaccount

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/integrationchatgptenterpriseaccount/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationChatgptEnterpriseAccountDataflowsOutputReference interface {
	cdktn.ComplexObject
	ChatgptEnterpriseAgentConsole() IntegrationChatgptEnterpriseAccountDataflowsChatgptEnterpriseAgentConsoleOutputReference
	ChatgptEnterpriseAgentConsoleInput() interface{}
	ChatgptEnterpriseCloudCostData() IntegrationChatgptEnterpriseAccountDataflowsChatgptEnterpriseCloudCostDataOutputReference
	ChatgptEnterpriseCloudCostDataInput() interface{}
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
	PutChatgptEnterpriseAgentConsole(value *IntegrationChatgptEnterpriseAccountDataflowsChatgptEnterpriseAgentConsole)
	PutChatgptEnterpriseCloudCostData(value *IntegrationChatgptEnterpriseAccountDataflowsChatgptEnterpriseCloudCostData)
	ResetChatgptEnterpriseAgentConsole()
	ResetChatgptEnterpriseCloudCostData()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for IntegrationChatgptEnterpriseAccountDataflowsOutputReference
type jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) ChatgptEnterpriseAgentConsole() IntegrationChatgptEnterpriseAccountDataflowsChatgptEnterpriseAgentConsoleOutputReference {
	var returns IntegrationChatgptEnterpriseAccountDataflowsChatgptEnterpriseAgentConsoleOutputReference
	_jsii_.Get(
		j,
		"chatgptEnterpriseAgentConsole",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) ChatgptEnterpriseAgentConsoleInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"chatgptEnterpriseAgentConsoleInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) ChatgptEnterpriseCloudCostData() IntegrationChatgptEnterpriseAccountDataflowsChatgptEnterpriseCloudCostDataOutputReference {
	var returns IntegrationChatgptEnterpriseAccountDataflowsChatgptEnterpriseCloudCostDataOutputReference
	_jsii_.Get(
		j,
		"chatgptEnterpriseCloudCostData",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) ChatgptEnterpriseCloudCostDataInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"chatgptEnterpriseCloudCostDataInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewIntegrationChatgptEnterpriseAccountDataflowsOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) IntegrationChatgptEnterpriseAccountDataflowsOutputReference {
	_init_.Initialize()

	if err := validateNewIntegrationChatgptEnterpriseAccountDataflowsOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationChatgptEnterpriseAccount.IntegrationChatgptEnterpriseAccountDataflowsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewIntegrationChatgptEnterpriseAccountDataflowsOutputReference_Override(i IntegrationChatgptEnterpriseAccountDataflowsOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationChatgptEnterpriseAccount.IntegrationChatgptEnterpriseAccountDataflowsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		i,
	)
}

func (j *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) PutChatgptEnterpriseAgentConsole(value *IntegrationChatgptEnterpriseAccountDataflowsChatgptEnterpriseAgentConsole) {
	if err := i.validatePutChatgptEnterpriseAgentConsoleParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putChatgptEnterpriseAgentConsole",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) PutChatgptEnterpriseCloudCostData(value *IntegrationChatgptEnterpriseAccountDataflowsChatgptEnterpriseCloudCostData) {
	if err := i.validatePutChatgptEnterpriseCloudCostDataParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putChatgptEnterpriseCloudCostData",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) ResetChatgptEnterpriseAgentConsole() {
	_jsii_.InvokeVoid(
		i,
		"resetChatgptEnterpriseAgentConsole",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) ResetChatgptEnterpriseCloudCostData() {
	_jsii_.InvokeVoid(
		i,
		"resetChatgptEnterpriseCloudCostData",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (i *jsiiProxy_IntegrationChatgptEnterpriseAccountDataflowsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

