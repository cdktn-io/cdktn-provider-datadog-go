// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationelasticcloudaccount

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/integrationelasticcloudaccount/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationElasticCloudAccountDataflowsOutputReference interface {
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
	ElasticCloudDetailedIndexStats() IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference
	ElasticCloudDetailedIndexStatsInput() interface{}
	ElasticCloudIndexStats() IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference
	ElasticCloudIndexStatsInput() interface{}
	ElasticCloudMetrics() IntegrationElasticCloudAccountDataflowsElasticCloudMetricsOutputReference
	ElasticCloudPendingTaskStats() IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference
	ElasticCloudPendingTaskStatsInput() interface{}
	ElasticCloudPrimaryShardGracefulTimeout() IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference
	ElasticCloudPrimaryShardGracefulTimeoutInput() interface{}
	ElasticCloudPrimaryShardStats() IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference
	ElasticCloudPrimaryShardStatsInput() interface{}
	ElasticCloudShardAllocationStats() IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference
	ElasticCloudShardAllocationStatsInput() interface{}
	ElasticCloudSlmStats() IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference
	ElasticCloudSlmStatsInput() interface{}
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
	PutElasticCloudDetailedIndexStats(value *IntegrationElasticCloudAccountDataflowsElasticCloudDetailedIndexStats)
	PutElasticCloudIndexStats(value *IntegrationElasticCloudAccountDataflowsElasticCloudIndexStats)
	PutElasticCloudPendingTaskStats(value *IntegrationElasticCloudAccountDataflowsElasticCloudPendingTaskStats)
	PutElasticCloudPrimaryShardGracefulTimeout(value *IntegrationElasticCloudAccountDataflowsElasticCloudPrimaryShardGracefulTimeout)
	PutElasticCloudPrimaryShardStats(value *IntegrationElasticCloudAccountDataflowsElasticCloudPrimaryShardStats)
	PutElasticCloudShardAllocationStats(value *IntegrationElasticCloudAccountDataflowsElasticCloudShardAllocationStats)
	PutElasticCloudSlmStats(value *IntegrationElasticCloudAccountDataflowsElasticCloudSlmStats)
	ResetElasticCloudDetailedIndexStats()
	ResetElasticCloudIndexStats()
	ResetElasticCloudPendingTaskStats()
	ResetElasticCloudPrimaryShardGracefulTimeout()
	ResetElasticCloudPrimaryShardStats()
	ResetElasticCloudShardAllocationStats()
	ResetElasticCloudSlmStats()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for IntegrationElasticCloudAccountDataflowsOutputReference
type jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ElasticCloudDetailedIndexStats() IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference {
	var returns IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference
	_jsii_.Get(
		j,
		"elasticCloudDetailedIndexStats",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ElasticCloudDetailedIndexStatsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"elasticCloudDetailedIndexStatsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ElasticCloudIndexStats() IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference {
	var returns IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference
	_jsii_.Get(
		j,
		"elasticCloudIndexStats",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ElasticCloudIndexStatsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"elasticCloudIndexStatsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ElasticCloudMetrics() IntegrationElasticCloudAccountDataflowsElasticCloudMetricsOutputReference {
	var returns IntegrationElasticCloudAccountDataflowsElasticCloudMetricsOutputReference
	_jsii_.Get(
		j,
		"elasticCloudMetrics",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ElasticCloudPendingTaskStats() IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference {
	var returns IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference
	_jsii_.Get(
		j,
		"elasticCloudPendingTaskStats",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ElasticCloudPendingTaskStatsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"elasticCloudPendingTaskStatsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ElasticCloudPrimaryShardGracefulTimeout() IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference {
	var returns IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference
	_jsii_.Get(
		j,
		"elasticCloudPrimaryShardGracefulTimeout",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ElasticCloudPrimaryShardGracefulTimeoutInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"elasticCloudPrimaryShardGracefulTimeoutInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ElasticCloudPrimaryShardStats() IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference {
	var returns IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference
	_jsii_.Get(
		j,
		"elasticCloudPrimaryShardStats",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ElasticCloudPrimaryShardStatsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"elasticCloudPrimaryShardStatsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ElasticCloudShardAllocationStats() IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference {
	var returns IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference
	_jsii_.Get(
		j,
		"elasticCloudShardAllocationStats",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ElasticCloudShardAllocationStatsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"elasticCloudShardAllocationStatsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ElasticCloudSlmStats() IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference {
	var returns IntegrationElasticCloudAccountDataflowsElasticCloudSlmStatsOutputReference
	_jsii_.Get(
		j,
		"elasticCloudSlmStats",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ElasticCloudSlmStatsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"elasticCloudSlmStatsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewIntegrationElasticCloudAccountDataflowsOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) IntegrationElasticCloudAccountDataflowsOutputReference {
	_init_.Initialize()

	if err := validateNewIntegrationElasticCloudAccountDataflowsOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationElasticCloudAccount.IntegrationElasticCloudAccountDataflowsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewIntegrationElasticCloudAccountDataflowsOutputReference_Override(i IntegrationElasticCloudAccountDataflowsOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationElasticCloudAccount.IntegrationElasticCloudAccountDataflowsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		i,
	)
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) PutElasticCloudDetailedIndexStats(value *IntegrationElasticCloudAccountDataflowsElasticCloudDetailedIndexStats) {
	if err := i.validatePutElasticCloudDetailedIndexStatsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putElasticCloudDetailedIndexStats",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) PutElasticCloudIndexStats(value *IntegrationElasticCloudAccountDataflowsElasticCloudIndexStats) {
	if err := i.validatePutElasticCloudIndexStatsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putElasticCloudIndexStats",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) PutElasticCloudPendingTaskStats(value *IntegrationElasticCloudAccountDataflowsElasticCloudPendingTaskStats) {
	if err := i.validatePutElasticCloudPendingTaskStatsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putElasticCloudPendingTaskStats",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) PutElasticCloudPrimaryShardGracefulTimeout(value *IntegrationElasticCloudAccountDataflowsElasticCloudPrimaryShardGracefulTimeout) {
	if err := i.validatePutElasticCloudPrimaryShardGracefulTimeoutParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putElasticCloudPrimaryShardGracefulTimeout",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) PutElasticCloudPrimaryShardStats(value *IntegrationElasticCloudAccountDataflowsElasticCloudPrimaryShardStats) {
	if err := i.validatePutElasticCloudPrimaryShardStatsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putElasticCloudPrimaryShardStats",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) PutElasticCloudShardAllocationStats(value *IntegrationElasticCloudAccountDataflowsElasticCloudShardAllocationStats) {
	if err := i.validatePutElasticCloudShardAllocationStatsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putElasticCloudShardAllocationStats",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) PutElasticCloudSlmStats(value *IntegrationElasticCloudAccountDataflowsElasticCloudSlmStats) {
	if err := i.validatePutElasticCloudSlmStatsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putElasticCloudSlmStats",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ResetElasticCloudDetailedIndexStats() {
	_jsii_.InvokeVoid(
		i,
		"resetElasticCloudDetailedIndexStats",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ResetElasticCloudIndexStats() {
	_jsii_.InvokeVoid(
		i,
		"resetElasticCloudIndexStats",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ResetElasticCloudPendingTaskStats() {
	_jsii_.InvokeVoid(
		i,
		"resetElasticCloudPendingTaskStats",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ResetElasticCloudPrimaryShardGracefulTimeout() {
	_jsii_.InvokeVoid(
		i,
		"resetElasticCloudPrimaryShardGracefulTimeout",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ResetElasticCloudPrimaryShardStats() {
	_jsii_.InvokeVoid(
		i,
		"resetElasticCloudPrimaryShardStats",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ResetElasticCloudShardAllocationStats() {
	_jsii_.InvokeVoid(
		i,
		"resetElasticCloudShardAllocationStats",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ResetElasticCloudSlmStats() {
	_jsii_.InvokeVoid(
		i,
		"resetElasticCloudSlmStats",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (i *jsiiProxy_IntegrationElasticCloudAccountDataflowsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

