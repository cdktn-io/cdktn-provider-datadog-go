// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package csmthreatsagentrule

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/csmthreatsagentrule/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type CsmThreatsAgentRuleActionsOutputReference interface {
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
	Hash() CsmThreatsAgentRuleActionsHashOutputReference
	HashInput() interface{}
	InternalValue() interface{}
	SetInternalValue(val interface{})
	Kill() CsmThreatsAgentRuleActionsKillOutputReference
	KillInput() interface{}
	NetworkFilter() CsmThreatsAgentRuleActionsNetworkFilterOutputReference
	NetworkFilterInput() interface{}
	Set() CsmThreatsAgentRuleActionsSetOutputReference
	SetInput() interface{}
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
	PutHash(value *CsmThreatsAgentRuleActionsHash)
	PutKill(value *CsmThreatsAgentRuleActionsKill)
	PutNetworkFilter(value *CsmThreatsAgentRuleActionsNetworkFilter)
	PutSet(value *CsmThreatsAgentRuleActionsSet)
	ResetHash()
	ResetKill()
	ResetNetworkFilter()
	ResetSet()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for CsmThreatsAgentRuleActionsOutputReference
type jsiiProxy_CsmThreatsAgentRuleActionsOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) Hash() CsmThreatsAgentRuleActionsHashOutputReference {
	var returns CsmThreatsAgentRuleActionsHashOutputReference
	_jsii_.Get(
		j,
		"hash",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) HashInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"hashInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) Kill() CsmThreatsAgentRuleActionsKillOutputReference {
	var returns CsmThreatsAgentRuleActionsKillOutputReference
	_jsii_.Get(
		j,
		"kill",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) KillInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"killInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) NetworkFilter() CsmThreatsAgentRuleActionsNetworkFilterOutputReference {
	var returns CsmThreatsAgentRuleActionsNetworkFilterOutputReference
	_jsii_.Get(
		j,
		"networkFilter",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) NetworkFilterInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"networkFilterInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) Set() CsmThreatsAgentRuleActionsSetOutputReference {
	var returns CsmThreatsAgentRuleActionsSetOutputReference
	_jsii_.Get(
		j,
		"set",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) SetInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"setInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewCsmThreatsAgentRuleActionsOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) CsmThreatsAgentRuleActionsOutputReference {
	_init_.Initialize()

	if err := validateNewCsmThreatsAgentRuleActionsOutputReferenceParameters(terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet); err != nil {
		panic(err)
	}
	j := jsiiProxy_CsmThreatsAgentRuleActionsOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.csmThreatsAgentRule.CsmThreatsAgentRuleActionsOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		&j,
	)

	return &j
}

func NewCsmThreatsAgentRuleActionsOutputReference_Override(c CsmThreatsAgentRuleActionsOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.csmThreatsAgentRule.CsmThreatsAgentRuleActionsOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		c,
	)
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := c.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		c,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := c.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		c,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := c.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		c,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := c.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		c,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := c.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		c,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := c.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		c,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := c.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		c,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := c.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		c,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := c.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		c,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		c,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := c.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		c,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) PutHash(value *CsmThreatsAgentRuleActionsHash) {
	if err := c.validatePutHashParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putHash",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) PutKill(value *CsmThreatsAgentRuleActionsKill) {
	if err := c.validatePutKillParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putKill",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) PutNetworkFilter(value *CsmThreatsAgentRuleActionsNetworkFilter) {
	if err := c.validatePutNetworkFilterParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putNetworkFilter",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) PutSet(value *CsmThreatsAgentRuleActionsSet) {
	if err := c.validatePutSetParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putSet",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) ResetHash() {
	_jsii_.InvokeVoid(
		c,
		"resetHash",
		nil, // no parameters
	)
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) ResetKill() {
	_jsii_.InvokeVoid(
		c,
		"resetKill",
		nil, // no parameters
	)
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) ResetNetworkFilter() {
	_jsii_.InvokeVoid(
		c,
		"resetNetworkFilter",
		nil, // no parameters
	)
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) ResetSet() {
	_jsii_.InvokeVoid(
		c,
		"resetSet",
		nil, // no parameters
	)
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := c.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		c,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CsmThreatsAgentRuleActionsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

