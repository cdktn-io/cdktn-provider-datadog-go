// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationnebiuscloudaccount

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/integrationnebiuscloudaccount/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference interface {
	cdktn.ComplexObject
	AccessKeyId() *string
	SetAccessKeyId(val *string)
	AccessKeyIdInput() *string
	AccessKeySecret() *string
	SetAccessKeySecret(val *string)
	AccessKeySecretInput() *string
	// Deprecated: Write-only: the provider never returns this value; reading it always yields null by protocol contract. The getter remains for compatibility and will be removed in a future prebuilt-provider major.
	AccessKeySecretWo() *string
	// Deprecated: Write-only: the provider never returns this value; reading it always yields null by protocol contract. The getter remains for compatibility and will be removed in a future prebuilt-provider major.
	SetAccessKeySecretWo(val *string)
	AccessKeySecretWoInput() *string
	AccessKeySecretWoVersion() *string
	SetAccessKeySecretWoVersion(val *string)
	AccessKeySecretWoVersionInput() *string
	BucketName() *string
	SetBucketName(val *string)
	BucketNameInput() *string
	BucketPrefixPath() *string
	SetBucketPrefixPath(val *string)
	BucketPrefixPathInput() *string
	BucketRegion() *string
	SetBucketRegion(val *string)
	BucketRegionInput() *string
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
	ResetAccessKeyId()
	ResetAccessKeySecret()
	ResetAccessKeySecretWo()
	ResetAccessKeySecretWoVersion()
	ResetBucketName()
	ResetBucketPrefixPath()
	ResetBucketRegion()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference
type jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) AccessKeyId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessKeyId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) AccessKeyIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessKeyIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) AccessKeySecret() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessKeySecret",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) AccessKeySecretInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessKeySecretInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) AccessKeySecretWo() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessKeySecretWo",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) AccessKeySecretWoInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessKeySecretWoInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) AccessKeySecretWoVersion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessKeySecretWoVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) AccessKeySecretWoVersionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessKeySecretWoVersionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) BucketName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"bucketName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) BucketNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"bucketNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) BucketPrefixPath() *string {
	var returns *string
	_jsii_.Get(
		j,
		"bucketPrefixPath",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) BucketPrefixPathInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"bucketPrefixPathInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) BucketRegion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"bucketRegion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) BucketRegionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"bucketRegionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewIntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference {
	_init_.Initialize()

	if err := validateNewIntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationNebiusCloudAccount.IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewIntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference_Override(i IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationNebiusCloudAccount.IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		i,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference)SetAccessKeyId(val *string) {
	if err := j.validateSetAccessKeyIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"accessKeyId",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference)SetAccessKeySecret(val *string) {
	if err := j.validateSetAccessKeySecretParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"accessKeySecret",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference)SetAccessKeySecretWo(val *string) {
	if err := j.validateSetAccessKeySecretWoParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"accessKeySecretWo",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference)SetAccessKeySecretWoVersion(val *string) {
	if err := j.validateSetAccessKeySecretWoVersionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"accessKeySecretWoVersion",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference)SetBucketName(val *string) {
	if err := j.validateSetBucketNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"bucketName",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference)SetBucketPrefixPath(val *string) {
	if err := j.validateSetBucketPrefixPathParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"bucketPrefixPath",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference)SetBucketRegion(val *string) {
	if err := j.validateSetBucketRegionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"bucketRegion",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) ResetAccessKeyId() {
	_jsii_.InvokeVoid(
		i,
		"resetAccessKeyId",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) ResetAccessKeySecret() {
	_jsii_.InvokeVoid(
		i,
		"resetAccessKeySecret",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) ResetAccessKeySecretWo() {
	_jsii_.InvokeVoid(
		i,
		"resetAccessKeySecretWo",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) ResetAccessKeySecretWoVersion() {
	_jsii_.InvokeVoid(
		i,
		"resetAccessKeySecretWoVersion",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) ResetBucketName() {
	_jsii_.InvokeVoid(
		i,
		"resetBucketName",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) ResetBucketPrefixPath() {
	_jsii_.InvokeVoid(
		i,
		"resetBucketPrefixPath",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) ResetBucketRegion() {
	_jsii_.InvokeVoid(
		i,
		"resetBucketRegion",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (i *jsiiProxy_IntegrationNebiusCloudAccountDataflowsNebiusCloudCostCollectionSettingsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

