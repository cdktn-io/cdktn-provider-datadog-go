// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationdatabricksaccount

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/integrationdatabricksaccount/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationDatabricksAccountAuthenticationOutputReference interface {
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
	DatabricksIntegrationAccountBearerTokenAuth() IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountBearerTokenAuthOutputReference
	DatabricksIntegrationAccountBearerTokenAuthInput() interface{}
	DatabricksIntegrationAccountOAuthAuth() IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountOAuthAuthOutputReference
	DatabricksIntegrationAccountOAuthAuthInput() interface{}
	DatabricksIntegrationAccountPrivateActionRunnerAuth() IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountPrivateActionRunnerAuthOutputReference
	DatabricksIntegrationAccountPrivateActionRunnerAuthInput() interface{}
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
	PutDatabricksIntegrationAccountBearerTokenAuth(value *IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountBearerTokenAuth)
	PutDatabricksIntegrationAccountOAuthAuth(value *IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountOAuthAuth)
	PutDatabricksIntegrationAccountPrivateActionRunnerAuth(value *IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountPrivateActionRunnerAuth)
	ResetDatabricksIntegrationAccountBearerTokenAuth()
	ResetDatabricksIntegrationAccountOAuthAuth()
	ResetDatabricksIntegrationAccountPrivateActionRunnerAuth()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for IntegrationDatabricksAccountAuthenticationOutputReference
type jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) DatabricksIntegrationAccountBearerTokenAuth() IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountBearerTokenAuthOutputReference {
	var returns IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountBearerTokenAuthOutputReference
	_jsii_.Get(
		j,
		"databricksIntegrationAccountBearerTokenAuth",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) DatabricksIntegrationAccountBearerTokenAuthInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"databricksIntegrationAccountBearerTokenAuthInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) DatabricksIntegrationAccountOAuthAuth() IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountOAuthAuthOutputReference {
	var returns IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountOAuthAuthOutputReference
	_jsii_.Get(
		j,
		"databricksIntegrationAccountOAuthAuth",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) DatabricksIntegrationAccountOAuthAuthInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"databricksIntegrationAccountOAuthAuthInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) DatabricksIntegrationAccountPrivateActionRunnerAuth() IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountPrivateActionRunnerAuthOutputReference {
	var returns IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountPrivateActionRunnerAuthOutputReference
	_jsii_.Get(
		j,
		"databricksIntegrationAccountPrivateActionRunnerAuth",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) DatabricksIntegrationAccountPrivateActionRunnerAuthInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"databricksIntegrationAccountPrivateActionRunnerAuthInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewIntegrationDatabricksAccountAuthenticationOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) IntegrationDatabricksAccountAuthenticationOutputReference {
	_init_.Initialize()

	if err := validateNewIntegrationDatabricksAccountAuthenticationOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationDatabricksAccount.IntegrationDatabricksAccountAuthenticationOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewIntegrationDatabricksAccountAuthenticationOutputReference_Override(i IntegrationDatabricksAccountAuthenticationOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationDatabricksAccount.IntegrationDatabricksAccountAuthenticationOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		i,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) PutDatabricksIntegrationAccountBearerTokenAuth(value *IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountBearerTokenAuth) {
	if err := i.validatePutDatabricksIntegrationAccountBearerTokenAuthParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putDatabricksIntegrationAccountBearerTokenAuth",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) PutDatabricksIntegrationAccountOAuthAuth(value *IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountOAuthAuth) {
	if err := i.validatePutDatabricksIntegrationAccountOAuthAuthParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putDatabricksIntegrationAccountOAuthAuth",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) PutDatabricksIntegrationAccountPrivateActionRunnerAuth(value *IntegrationDatabricksAccountAuthenticationDatabricksIntegrationAccountPrivateActionRunnerAuth) {
	if err := i.validatePutDatabricksIntegrationAccountPrivateActionRunnerAuthParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putDatabricksIntegrationAccountPrivateActionRunnerAuth",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) ResetDatabricksIntegrationAccountBearerTokenAuth() {
	_jsii_.InvokeVoid(
		i,
		"resetDatabricksIntegrationAccountBearerTokenAuth",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) ResetDatabricksIntegrationAccountOAuthAuth() {
	_jsii_.InvokeVoid(
		i,
		"resetDatabricksIntegrationAccountOAuthAuth",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) ResetDatabricksIntegrationAccountPrivateActionRunnerAuth() {
	_jsii_.InvokeVoid(
		i,
		"resetDatabricksIntegrationAccountPrivateActionRunnerAuth",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (i *jsiiProxy_IntegrationDatabricksAccountAuthenticationOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

