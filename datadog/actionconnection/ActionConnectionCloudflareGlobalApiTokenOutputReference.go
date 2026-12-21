// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package actionconnection

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/actionconnection/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ActionConnectionCloudflareGlobalApiTokenOutputReference interface {
	cdktn.ComplexObject
	AuthEmail() *string
	SetAuthEmail(val *string)
	AuthEmailAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	AuthEmailAwsSecretsManagerInput() interface{}
	AuthEmailInput() *string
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
	GlobalApiKey() *string
	SetGlobalApiKey(val *string)
	GlobalApiKeyAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	GlobalApiKeyAwsSecretsManagerInput() interface{}
	GlobalApiKeyInput() *string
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
	PutAuthEmailAwsSecretsManager(value *ActionConnectionCloudflareGlobalApiTokenAuthEmailAwsSecretsManager)
	PutGlobalApiKeyAwsSecretsManager(value *ActionConnectionCloudflareGlobalApiTokenGlobalApiKeyAwsSecretsManager)
	ResetAuthEmail()
	ResetAuthEmailAwsSecretsManager()
	ResetGlobalApiKey()
	ResetGlobalApiKeyAwsSecretsManager()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for ActionConnectionCloudflareGlobalApiTokenOutputReference
type jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) AuthEmail() *string {
	var returns *string
	_jsii_.Get(
		j,
		"authEmail",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) AuthEmailAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference {
	var returns ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	_jsii_.Get(
		j,
		"authEmailAwsSecretsManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) AuthEmailAwsSecretsManagerInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"authEmailAwsSecretsManagerInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) AuthEmailInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"authEmailInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) GlobalApiKey() *string {
	var returns *string
	_jsii_.Get(
		j,
		"globalApiKey",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) GlobalApiKeyAwsSecretsManager() ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference {
	var returns ActionConnectionSplitApiKeyApiKeyAwsSecretsManagerOutputReference
	_jsii_.Get(
		j,
		"globalApiKeyAwsSecretsManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) GlobalApiKeyAwsSecretsManagerInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"globalApiKeyAwsSecretsManagerInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) GlobalApiKeyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"globalApiKeyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewActionConnectionCloudflareGlobalApiTokenOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) ActionConnectionCloudflareGlobalApiTokenOutputReference {
	_init_.Initialize()

	if err := validateNewActionConnectionCloudflareGlobalApiTokenOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.actionConnection.ActionConnectionCloudflareGlobalApiTokenOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewActionConnectionCloudflareGlobalApiTokenOutputReference_Override(a ActionConnectionCloudflareGlobalApiTokenOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.actionConnection.ActionConnectionCloudflareGlobalApiTokenOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		a,
	)
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference)SetAuthEmail(val *string) {
	if err := j.validateSetAuthEmailParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"authEmail",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference)SetGlobalApiKey(val *string) {
	if err := j.validateSetGlobalApiKeyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"globalApiKey",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) PutAuthEmailAwsSecretsManager(value *ActionConnectionCloudflareGlobalApiTokenAuthEmailAwsSecretsManager) {
	if err := a.validatePutAuthEmailAwsSecretsManagerParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putAuthEmailAwsSecretsManager",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) PutGlobalApiKeyAwsSecretsManager(value *ActionConnectionCloudflareGlobalApiTokenGlobalApiKeyAwsSecretsManager) {
	if err := a.validatePutGlobalApiKeyAwsSecretsManagerParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putGlobalApiKeyAwsSecretsManager",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) ResetAuthEmail() {
	_jsii_.InvokeVoid(
		a,
		"resetAuthEmail",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) ResetAuthEmailAwsSecretsManager() {
	_jsii_.InvokeVoid(
		a,
		"resetAuthEmailAwsSecretsManager",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) ResetGlobalApiKey() {
	_jsii_.InvokeVoid(
		a,
		"resetGlobalApiKey",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) ResetGlobalApiKeyAwsSecretsManager() {
	_jsii_.InvokeVoid(
		a,
		"resetGlobalApiKeyAwsSecretsManager",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (a *jsiiProxy_ActionConnectionCloudflareGlobalApiTokenOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

