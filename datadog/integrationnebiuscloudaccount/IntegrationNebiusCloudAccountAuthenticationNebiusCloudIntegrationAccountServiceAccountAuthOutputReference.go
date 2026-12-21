// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationnebiuscloudaccount

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/integrationnebiuscloudaccount/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference interface {
	cdktn.ComplexObject
	AuthType() *string
	SetAuthType(val *string)
	AuthTypeInput() *string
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
	PrivateKey() *string
	SetPrivateKey(val *string)
	PrivateKeyInput() *string
	// Deprecated: Write-only: the provider never returns this value; reading it always yields null by protocol contract. The getter remains for compatibility and will be removed in a future prebuilt-provider major.
	PrivateKeyWo() *string
	// Deprecated: Write-only: the provider never returns this value; reading it always yields null by protocol contract. The getter remains for compatibility and will be removed in a future prebuilt-provider major.
	SetPrivateKeyWo(val *string)
	PrivateKeyWoInput() *string
	PrivateKeyWoVersion() *string
	SetPrivateKeyWoVersion(val *string)
	PrivateKeyWoVersionInput() *string
	PublicKeyId() *string
	SetPublicKeyId(val *string)
	PublicKeyIdInput() *string
	ServiceAccountId() *string
	SetServiceAccountId(val *string)
	ServiceAccountIdInput() *string
	StaticApiKey() *string
	SetStaticApiKey(val *string)
	StaticApiKeyInput() *string
	// Deprecated: Write-only: the provider never returns this value; reading it always yields null by protocol contract. The getter remains for compatibility and will be removed in a future prebuilt-provider major.
	StaticApiKeyWo() *string
	// Deprecated: Write-only: the provider never returns this value; reading it always yields null by protocol contract. The getter remains for compatibility and will be removed in a future prebuilt-provider major.
	SetStaticApiKeyWo(val *string)
	StaticApiKeyWoInput() *string
	StaticApiKeyWoVersion() *string
	SetStaticApiKeyWoVersion(val *string)
	StaticApiKeyWoVersionInput() *string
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
	ResetAuthType()
	ResetPrivateKey()
	ResetPrivateKeyWo()
	ResetPrivateKeyWoVersion()
	ResetPublicKeyId()
	ResetStaticApiKey()
	ResetStaticApiKeyWo()
	ResetStaticApiKeyWoVersion()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference
type jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) AuthType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"authType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) AuthTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"authTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) PrivateKey() *string {
	var returns *string
	_jsii_.Get(
		j,
		"privateKey",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) PrivateKeyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"privateKeyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) PrivateKeyWo() *string {
	var returns *string
	_jsii_.Get(
		j,
		"privateKeyWo",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) PrivateKeyWoInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"privateKeyWoInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) PrivateKeyWoVersion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"privateKeyWoVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) PrivateKeyWoVersionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"privateKeyWoVersionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) PublicKeyId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"publicKeyId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) PublicKeyIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"publicKeyIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) ServiceAccountId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) ServiceAccountIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) StaticApiKey() *string {
	var returns *string
	_jsii_.Get(
		j,
		"staticApiKey",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) StaticApiKeyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"staticApiKeyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) StaticApiKeyWo() *string {
	var returns *string
	_jsii_.Get(
		j,
		"staticApiKeyWo",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) StaticApiKeyWoInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"staticApiKeyWoInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) StaticApiKeyWoVersion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"staticApiKeyWoVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) StaticApiKeyWoVersionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"staticApiKeyWoVersionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewIntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference {
	_init_.Initialize()

	if err := validateNewIntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationNebiusCloudAccount.IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewIntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference_Override(i IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationNebiusCloudAccount.IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		i,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference)SetAuthType(val *string) {
	if err := j.validateSetAuthTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"authType",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference)SetPrivateKey(val *string) {
	if err := j.validateSetPrivateKeyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"privateKey",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference)SetPrivateKeyWo(val *string) {
	if err := j.validateSetPrivateKeyWoParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"privateKeyWo",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference)SetPrivateKeyWoVersion(val *string) {
	if err := j.validateSetPrivateKeyWoVersionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"privateKeyWoVersion",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference)SetPublicKeyId(val *string) {
	if err := j.validateSetPublicKeyIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"publicKeyId",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference)SetServiceAccountId(val *string) {
	if err := j.validateSetServiceAccountIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"serviceAccountId",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference)SetStaticApiKey(val *string) {
	if err := j.validateSetStaticApiKeyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"staticApiKey",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference)SetStaticApiKeyWo(val *string) {
	if err := j.validateSetStaticApiKeyWoParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"staticApiKeyWo",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference)SetStaticApiKeyWoVersion(val *string) {
	if err := j.validateSetStaticApiKeyWoVersionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"staticApiKeyWoVersion",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) ResetAuthType() {
	_jsii_.InvokeVoid(
		i,
		"resetAuthType",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) ResetPrivateKey() {
	_jsii_.InvokeVoid(
		i,
		"resetPrivateKey",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) ResetPrivateKeyWo() {
	_jsii_.InvokeVoid(
		i,
		"resetPrivateKeyWo",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) ResetPrivateKeyWoVersion() {
	_jsii_.InvokeVoid(
		i,
		"resetPrivateKeyWoVersion",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) ResetPublicKeyId() {
	_jsii_.InvokeVoid(
		i,
		"resetPublicKeyId",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) ResetStaticApiKey() {
	_jsii_.InvokeVoid(
		i,
		"resetStaticApiKey",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) ResetStaticApiKeyWo() {
	_jsii_.InvokeVoid(
		i,
		"resetStaticApiKeyWo",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) ResetStaticApiKeyWoVersion() {
	_jsii_.InvokeVoid(
		i,
		"resetStaticApiKeyWoVersion",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountAuthenticationNebiusCloudIntegrationAccountServiceAccountAuthOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

