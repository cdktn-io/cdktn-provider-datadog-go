// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationnebiuscloudaccount

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/integrationnebiuscloudaccount/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationNebiusCloudAccountDataflowsOutputReference interface {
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
	NebiusCloudCostCollection() IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionOutputReference
	NebiusCloudCostCollectionInput() interface{}
	NebiusCloudLogs() IntegrationNebiusCloudAccountDataflowsNebiusCloudLogsOutputReference
	NebiusCloudLogsInput() interface{}
	NebiusCloudResources() IntegrationNebiusCloudAccountDataflowsNebiusCloudResourcesOutputReference
	NebiusCloudResourcesInput() interface{}
	NebiusCloudServiceQuotaCollection() IntegrationNebiusCloudAccountDataflowsNebiusCloudResourcesOutputReference
	NebiusCloudServiceQuotaCollectionInput() interface{}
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
	PutNebiusCloudCostCollection(value *IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollection)
	PutNebiusCloudLogs(value *IntegrationNebiusCloudAccountDataflowsNebiusCloudLogs)
	PutNebiusCloudResources(value *IntegrationNebiusCloudAccountDataflowsNebiusCloudResources)
	PutNebiusCloudServiceQuotaCollection(value *IntegrationNebiusCloudAccountDataflowsNebiusCloudServiceQuotaCollection)
	ResetNebiusCloudCostCollection()
	ResetNebiusCloudLogs()
	ResetNebiusCloudResources()
	ResetNebiusCloudServiceQuotaCollection()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for IntegrationNebiusCloudAccountDataflowsOutputReference
type jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) NebiusCloudCostCollection() IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionOutputReference {
	var returns IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionOutputReference
	_jsii_.Get(
		j,
		"nebiusCloudCostCollection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) NebiusCloudCostCollectionInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"nebiusCloudCostCollectionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) NebiusCloudLogs() IntegrationNebiusCloudAccountDataflowsNebiusCloudLogsOutputReference {
	var returns IntegrationNebiusCloudAccountDataflowsNebiusCloudLogsOutputReference
	_jsii_.Get(
		j,
		"nebiusCloudLogs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) NebiusCloudLogsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"nebiusCloudLogsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) NebiusCloudResources() IntegrationNebiusCloudAccountDataflowsNebiusCloudResourcesOutputReference {
	var returns IntegrationNebiusCloudAccountDataflowsNebiusCloudResourcesOutputReference
	_jsii_.Get(
		j,
		"nebiusCloudResources",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) NebiusCloudResourcesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"nebiusCloudResourcesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) NebiusCloudServiceQuotaCollection() IntegrationNebiusCloudAccountDataflowsNebiusCloudResourcesOutputReference {
	var returns IntegrationNebiusCloudAccountDataflowsNebiusCloudResourcesOutputReference
	_jsii_.Get(
		j,
		"nebiusCloudServiceQuotaCollection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) NebiusCloudServiceQuotaCollectionInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"nebiusCloudServiceQuotaCollectionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewIntegrationNebiusCloudAccountDataflowsOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) IntegrationNebiusCloudAccountDataflowsOutputReference {
	_init_.Initialize()

	if err := validateNewIntegrationNebiusCloudAccountDataflowsOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationNebiusCloudAccount.IntegrationNebiusCloudAccountDataflowsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewIntegrationNebiusCloudAccountDataflowsOutputReference_Override(i IntegrationNebiusCloudAccountDataflowsOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationNebiusCloudAccount.IntegrationNebiusCloudAccountDataflowsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		i,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) PutNebiusCloudCostCollection(value *IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollection) {
	if err := i.validatePutNebiusCloudCostCollectionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putNebiusCloudCostCollection",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) PutNebiusCloudLogs(value *IntegrationNebiusCloudAccountDataflowsNebiusCloudLogs) {
	if err := i.validatePutNebiusCloudLogsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putNebiusCloudLogs",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) PutNebiusCloudResources(value *IntegrationNebiusCloudAccountDataflowsNebiusCloudResources) {
	if err := i.validatePutNebiusCloudResourcesParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putNebiusCloudResources",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) PutNebiusCloudServiceQuotaCollection(value *IntegrationNebiusCloudAccountDataflowsNebiusCloudServiceQuotaCollection) {
	if err := i.validatePutNebiusCloudServiceQuotaCollectionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putNebiusCloudServiceQuotaCollection",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) ResetNebiusCloudCostCollection() {
	_jsii_.InvokeVoid(
		i,
		"resetNebiusCloudCostCollection",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) ResetNebiusCloudLogs() {
	_jsii_.InvokeVoid(
		i,
		"resetNebiusCloudLogs",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) ResetNebiusCloudResources() {
	_jsii_.InvokeVoid(
		i,
		"resetNebiusCloudResources",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) ResetNebiusCloudServiceQuotaCollection() {
	_jsii_.InvokeVoid(
		i,
		"resetNebiusCloudServiceQuotaCollection",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

