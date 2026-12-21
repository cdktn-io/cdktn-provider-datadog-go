// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationtemporalcloudopenmetricsaccount

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/integrationtemporalcloudopenmetricsaccount/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference interface {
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

// The jsii proxy struct for IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference
type jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) AuthType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"authType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) AuthTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"authTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) Token() *string {
	var returns *string
	_jsii_.Get(
		j,
		"token",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) TokenInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"tokenInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) TokenWo() *string {
	var returns *string
	_jsii_.Get(
		j,
		"tokenWo",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) TokenWoInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"tokenWoInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) TokenWoVersion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"tokenWoVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) TokenWoVersionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"tokenWoVersionInput",
		&returns,
	)
	return returns
}


func NewIntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference {
	_init_.Initialize()

	if err := validateNewIntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationTemporalCloudOpenmetricsAccount.IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewIntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference_Override(i IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationTemporalCloudOpenmetricsAccount.IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		i,
	)
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference)SetAuthType(val *string) {
	if err := j.validateSetAuthTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"authType",
		val,
	)
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference)SetToken(val *string) {
	if err := j.validateSetTokenParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"token",
		val,
	)
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference)SetTokenWo(val *string) {
	if err := j.validateSetTokenWoParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tokenWo",
		val,
	)
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference)SetTokenWoVersion(val *string) {
	if err := j.validateSetTokenWoVersionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tokenWoVersion",
		val,
	)
}

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) ResetAuthType() {
	_jsii_.InvokeVoid(
		i,
		"resetAuthType",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) ResetToken() {
	_jsii_.InvokeVoid(
		i,
		"resetToken",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) ResetTokenWo() {
	_jsii_.InvokeVoid(
		i,
		"resetTokenWo",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) ResetTokenWoVersion() {
	_jsii_.InvokeVoid(
		i,
		"resetTokenWoVersion",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

