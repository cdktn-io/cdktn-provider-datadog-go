// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationopenaiauditlogsaccount

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/integrationopenaiauditlogsaccount/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference interface {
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
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	Token() *string
	SetToken(val *string)
	TokenInput() *string
	// Deprecated: Write-only: the provider never returns this value; reading it always yields null by protocol contract. The getter remains for compatibility and will be removed in a future prebuilt-provider major.
	TokenWo() *string
	// Deprecated: Write-only: the provider never returns this value; reading it always yields null by protocol contract. The getter remains for compatibility and will be removed in a future prebuilt-provider major.
	SetTokenWo(val *string)
	TokenWoInput() *string
	TokenWoVersion() *string
	SetTokenWoVersion(val *string)
	TokenWoVersionInput() *string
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
	ResetToken()
	ResetTokenWo()
	ResetTokenWoVersion()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference
type jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) AuthType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"authType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) AuthTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"authTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) Token() *string {
	var returns *string
	_jsii_.Get(
		j,
		"token",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) TokenInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"tokenInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) TokenWo() *string {
	var returns *string
	_jsii_.Get(
		j,
		"tokenWo",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) TokenWoInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"tokenWoInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) TokenWoVersion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"tokenWoVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) TokenWoVersionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"tokenWoVersionInput",
		&returns,
	)
	return returns
}


func NewIntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference {
	_init_.Initialize()

	if err := validateNewIntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationOpenaiAuditLogsAccount.IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewIntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference_Override(i IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationOpenaiAuditLogsAccount.IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		i,
	)
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference)SetAuthType(val *string) {
	if err := j.validateSetAuthTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"authType",
		val,
	)
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference)SetToken(val *string) {
	if err := j.validateSetTokenParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"token",
		val,
	)
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference)SetTokenWo(val *string) {
	if err := j.validateSetTokenWoParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tokenWo",
		val,
	)
}

func (j *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference)SetTokenWoVersion(val *string) {
	if err := j.validateSetTokenWoVersionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tokenWoVersion",
		val,
	)
}

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) ResetAuthType() {
	_jsii_.InvokeVoid(
		i,
		"resetAuthType",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) ResetToken() {
	_jsii_.InvokeVoid(
		i,
		"resetToken",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) ResetTokenWo() {
	_jsii_.InvokeVoid(
		i,
		"resetTokenWo",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) ResetTokenWoVersion() {
	_jsii_.InvokeVoid(
		i,
		"resetTokenWoVersion",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (i *jsiiProxy_IntegrationOpenaiAuditLogsAccountAuthenticationOpenAiAuditLogsIntegrationAccountBearerTokenAuthOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

