// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionconnection

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/actionconnection/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ActionConnectionServiceNowBasicAuthOutputReference interface {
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
	Instance() *string
	SetInstance(val *string)
	InstanceAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	InstanceAwsSecretsManagerInput() interface{}
	InstanceInput() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	Password() *string
	SetPassword(val *string)
	PasswordAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	PasswordAwsSecretsManagerInput() interface{}
	PasswordInput() *string
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	Username() *string
	SetUsername(val *string)
	UsernameAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	UsernameAwsSecretsManagerInput() interface{}
	UsernameInput() *string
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
	PutInstanceAwsSecretsManager(value *ActionConnectionServiceNowBasicAuthInstanceAwsSecretsManager)
	PutPasswordAwsSecretsManager(value *ActionConnectionServiceNowBasicAuthPasswordAwsSecretsManager)
	PutUsernameAwsSecretsManager(value *ActionConnectionServiceNowBasicAuthUsernameAwsSecretsManager)
	ResetInstance()
	ResetInstanceAwsSecretsManager()
	ResetPassword()
	ResetPasswordAwsSecretsManager()
	ResetUsername()
	ResetUsernameAwsSecretsManager()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for ActionConnectionServiceNowBasicAuthOutputReference
type jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) Instance() *string {
	var returns *string
	_jsii_.Get(
		j,
		"instance",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) InstanceAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference {
	var returns ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	_jsii_.Get(
		j,
		"instanceAwsSecretsManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) InstanceAwsSecretsManagerInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"instanceAwsSecretsManagerInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) InstanceInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"instanceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) Password() *string {
	var returns *string
	_jsii_.Get(
		j,
		"password",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) PasswordAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference {
	var returns ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	_jsii_.Get(
		j,
		"passwordAwsSecretsManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) PasswordAwsSecretsManagerInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"passwordAwsSecretsManagerInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) PasswordInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"passwordInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) Username() *string {
	var returns *string
	_jsii_.Get(
		j,
		"username",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) UsernameAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference {
	var returns ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	_jsii_.Get(
		j,
		"usernameAwsSecretsManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) UsernameAwsSecretsManagerInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"usernameAwsSecretsManagerInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) UsernameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"usernameInput",
		&returns,
	)
	return returns
}


func NewActionConnectionServiceNowBasicAuthOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) ActionConnectionServiceNowBasicAuthOutputReference {
	_init_.Initialize()

	if err := validateNewActionConnectionServiceNowBasicAuthOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.actionConnection.ActionConnectionServiceNowBasicAuthOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewActionConnectionServiceNowBasicAuthOutputReference_Override(a ActionConnectionServiceNowBasicAuthOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.actionConnection.ActionConnectionServiceNowBasicAuthOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		a,
	)
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference)SetInstance(val *string) {
	if err := j.validateSetInstanceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"instance",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference)SetPassword(val *string) {
	if err := j.validateSetPasswordParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"password",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference)SetUsername(val *string) {
	if err := j.validateSetUsernameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"username",
		val,
	)
}

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) PutInstanceAwsSecretsManager(value *ActionConnectionServiceNowBasicAuthInstanceAwsSecretsManager) {
	if err := a.validatePutInstanceAwsSecretsManagerParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putInstanceAwsSecretsManager",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) PutPasswordAwsSecretsManager(value *ActionConnectionServiceNowBasicAuthPasswordAwsSecretsManager) {
	if err := a.validatePutPasswordAwsSecretsManagerParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putPasswordAwsSecretsManager",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) PutUsernameAwsSecretsManager(value *ActionConnectionServiceNowBasicAuthUsernameAwsSecretsManager) {
	if err := a.validatePutUsernameAwsSecretsManagerParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putUsernameAwsSecretsManager",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) ResetInstance() {
	_jsii_.InvokeVoid(
		a,
		"resetInstance",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) ResetInstanceAwsSecretsManager() {
	_jsii_.InvokeVoid(
		a,
		"resetInstanceAwsSecretsManager",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) ResetPassword() {
	_jsii_.InvokeVoid(
		a,
		"resetPassword",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) ResetPasswordAwsSecretsManager() {
	_jsii_.InvokeVoid(
		a,
		"resetPasswordAwsSecretsManager",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) ResetUsername() {
	_jsii_.InvokeVoid(
		a,
		"resetUsername",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) ResetUsernameAwsSecretsManager() {
	_jsii_.InvokeVoid(
		a,
		"resetUsernameAwsSecretsManager",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (a *jsiiProxy_ActionConnectionServiceNowBasicAuthOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

