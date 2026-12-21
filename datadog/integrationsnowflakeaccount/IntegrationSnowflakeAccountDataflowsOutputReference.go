// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package integrationsnowflakeaccount

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/integrationsnowflakeaccount/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IntegrationSnowflakeAccountDataflowsOutputReference interface {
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
	SnowflakeAccountUsageMetrics() IntegrationSnowflakeAccountDataflowsSnowflakeAccountUsageMetricsOutputReference
	SnowflakeAccountUsageMetricsInput() interface{}
	SnowflakeCloudCostMetrics() IntegrationSnowflakeAccountDataflowsSnowflakeCloudCostMetricsOutputReference
	SnowflakeCloudCostMetricsInput() interface{}
	SnowflakeDataObservabilityQualityMonitoring() IntegrationSnowflakeAccountDataflowsSnowflakeDataObservabilityQualityMonitoringOutputReference
	SnowflakeDataObservabilityQualityMonitoringInput() interface{}
	SnowflakeEventTableLogs() IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsOutputReference
	SnowflakeEventTableLogsInput() interface{}
	SnowflakeOrganizationUsageMetrics() IntegrationSnowflakeAccountDataflowsSnowflakeOrganizationUsageMetricsOutputReference
	SnowflakeOrganizationUsageMetricsInput() interface{}
	SnowflakeQueryHistoryLogs() IntegrationSnowflakeAccountDataflowsSnowflakeQueryHistoryLogsOutputReference
	SnowflakeQueryHistoryLogsInput() interface{}
	SnowflakeSecurityLogs() IntegrationSnowflakeAccountDataflowsSnowflakeSecurityLogsOutputReference
	SnowflakeSecurityLogsInput() interface{}
	SnowflakeTaskHistoryLogs() IntegrationSnowflakeAccountDataflowsSnowflakeTaskHistoryLogsOutputReference
	SnowflakeTaskHistoryLogsInput() interface{}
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
	PutSnowflakeAccountUsageMetrics(value *IntegrationSnowflakeAccountDataflowsSnowflakeAccountUsageMetrics)
	PutSnowflakeCloudCostMetrics(value *IntegrationSnowflakeAccountDataflowsSnowflakeCloudCostMetrics)
	PutSnowflakeDataObservabilityQualityMonitoring(value *IntegrationSnowflakeAccountDataflowsSnowflakeDataObservabilityQualityMonitoring)
	PutSnowflakeEventTableLogs(value *IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogs)
	PutSnowflakeOrganizationUsageMetrics(value *IntegrationSnowflakeAccountDataflowsSnowflakeOrganizationUsageMetrics)
	PutSnowflakeQueryHistoryLogs(value *IntegrationSnowflakeAccountDataflowsSnowflakeQueryHistoryLogs)
	PutSnowflakeSecurityLogs(value *IntegrationSnowflakeAccountDataflowsSnowflakeSecurityLogs)
	PutSnowflakeTaskHistoryLogs(value *IntegrationSnowflakeAccountDataflowsSnowflakeTaskHistoryLogs)
	ResetSnowflakeAccountUsageMetrics()
	ResetSnowflakeCloudCostMetrics()
	ResetSnowflakeDataObservabilityQualityMonitoring()
	ResetSnowflakeEventTableLogs()
	ResetSnowflakeOrganizationUsageMetrics()
	ResetSnowflakeQueryHistoryLogs()
	ResetSnowflakeSecurityLogs()
	ResetSnowflakeTaskHistoryLogs()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for IntegrationSnowflakeAccountDataflowsOutputReference
type jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) SnowflakeAccountUsageMetrics() IntegrationSnowflakeAccountDataflowsSnowflakeAccountUsageMetricsOutputReference {
	var returns IntegrationSnowflakeAccountDataflowsSnowflakeAccountUsageMetricsOutputReference
	_jsii_.Get(
		j,
		"snowflakeAccountUsageMetrics",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) SnowflakeAccountUsageMetricsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"snowflakeAccountUsageMetricsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) SnowflakeCloudCostMetrics() IntegrationSnowflakeAccountDataflowsSnowflakeCloudCostMetricsOutputReference {
	var returns IntegrationSnowflakeAccountDataflowsSnowflakeCloudCostMetricsOutputReference
	_jsii_.Get(
		j,
		"snowflakeCloudCostMetrics",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) SnowflakeCloudCostMetricsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"snowflakeCloudCostMetricsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) SnowflakeDataObservabilityQualityMonitoring() IntegrationSnowflakeAccountDataflowsSnowflakeDataObservabilityQualityMonitoringOutputReference {
	var returns IntegrationSnowflakeAccountDataflowsSnowflakeDataObservabilityQualityMonitoringOutputReference
	_jsii_.Get(
		j,
		"snowflakeDataObservabilityQualityMonitoring",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) SnowflakeDataObservabilityQualityMonitoringInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"snowflakeDataObservabilityQualityMonitoringInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) SnowflakeEventTableLogs() IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsOutputReference {
	var returns IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogsOutputReference
	_jsii_.Get(
		j,
		"snowflakeEventTableLogs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) SnowflakeEventTableLogsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"snowflakeEventTableLogsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) SnowflakeOrganizationUsageMetrics() IntegrationSnowflakeAccountDataflowsSnowflakeOrganizationUsageMetricsOutputReference {
	var returns IntegrationSnowflakeAccountDataflowsSnowflakeOrganizationUsageMetricsOutputReference
	_jsii_.Get(
		j,
		"snowflakeOrganizationUsageMetrics",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) SnowflakeOrganizationUsageMetricsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"snowflakeOrganizationUsageMetricsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) SnowflakeQueryHistoryLogs() IntegrationSnowflakeAccountDataflowsSnowflakeQueryHistoryLogsOutputReference {
	var returns IntegrationSnowflakeAccountDataflowsSnowflakeQueryHistoryLogsOutputReference
	_jsii_.Get(
		j,
		"snowflakeQueryHistoryLogs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) SnowflakeQueryHistoryLogsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"snowflakeQueryHistoryLogsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) SnowflakeSecurityLogs() IntegrationSnowflakeAccountDataflowsSnowflakeSecurityLogsOutputReference {
	var returns IntegrationSnowflakeAccountDataflowsSnowflakeSecurityLogsOutputReference
	_jsii_.Get(
		j,
		"snowflakeSecurityLogs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) SnowflakeSecurityLogsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"snowflakeSecurityLogsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) SnowflakeTaskHistoryLogs() IntegrationSnowflakeAccountDataflowsSnowflakeTaskHistoryLogsOutputReference {
	var returns IntegrationSnowflakeAccountDataflowsSnowflakeTaskHistoryLogsOutputReference
	_jsii_.Get(
		j,
		"snowflakeTaskHistoryLogs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) SnowflakeTaskHistoryLogsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"snowflakeTaskHistoryLogsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewIntegrationSnowflakeAccountDataflowsOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) IntegrationSnowflakeAccountDataflowsOutputReference {
	_init_.Initialize()

	if err := validateNewIntegrationSnowflakeAccountDataflowsOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationSnowflakeAccount.IntegrationSnowflakeAccountDataflowsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewIntegrationSnowflakeAccountDataflowsOutputReference_Override(i IntegrationSnowflakeAccountDataflowsOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.integrationSnowflakeAccount.IntegrationSnowflakeAccountDataflowsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		i,
	)
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		i,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) PutSnowflakeAccountUsageMetrics(value *IntegrationSnowflakeAccountDataflowsSnowflakeAccountUsageMetrics) {
	if err := i.validatePutSnowflakeAccountUsageMetricsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putSnowflakeAccountUsageMetrics",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) PutSnowflakeCloudCostMetrics(value *IntegrationSnowflakeAccountDataflowsSnowflakeCloudCostMetrics) {
	if err := i.validatePutSnowflakeCloudCostMetricsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putSnowflakeCloudCostMetrics",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) PutSnowflakeDataObservabilityQualityMonitoring(value *IntegrationSnowflakeAccountDataflowsSnowflakeDataObservabilityQualityMonitoring) {
	if err := i.validatePutSnowflakeDataObservabilityQualityMonitoringParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putSnowflakeDataObservabilityQualityMonitoring",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) PutSnowflakeEventTableLogs(value *IntegrationSnowflakeAccountDataflowsSnowflakeEventTableLogs) {
	if err := i.validatePutSnowflakeEventTableLogsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putSnowflakeEventTableLogs",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) PutSnowflakeOrganizationUsageMetrics(value *IntegrationSnowflakeAccountDataflowsSnowflakeOrganizationUsageMetrics) {
	if err := i.validatePutSnowflakeOrganizationUsageMetricsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putSnowflakeOrganizationUsageMetrics",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) PutSnowflakeQueryHistoryLogs(value *IntegrationSnowflakeAccountDataflowsSnowflakeQueryHistoryLogs) {
	if err := i.validatePutSnowflakeQueryHistoryLogsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putSnowflakeQueryHistoryLogs",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) PutSnowflakeSecurityLogs(value *IntegrationSnowflakeAccountDataflowsSnowflakeSecurityLogs) {
	if err := i.validatePutSnowflakeSecurityLogsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putSnowflakeSecurityLogs",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) PutSnowflakeTaskHistoryLogs(value *IntegrationSnowflakeAccountDataflowsSnowflakeTaskHistoryLogs) {
	if err := i.validatePutSnowflakeTaskHistoryLogsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"putSnowflakeTaskHistoryLogs",
		[]interface{}{value},
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) ResetSnowflakeAccountUsageMetrics() {
	_jsii_.InvokeVoid(
		i,
		"resetSnowflakeAccountUsageMetrics",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) ResetSnowflakeCloudCostMetrics() {
	_jsii_.InvokeVoid(
		i,
		"resetSnowflakeCloudCostMetrics",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) ResetSnowflakeDataObservabilityQualityMonitoring() {
	_jsii_.InvokeVoid(
		i,
		"resetSnowflakeDataObservabilityQualityMonitoring",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) ResetSnowflakeEventTableLogs() {
	_jsii_.InvokeVoid(
		i,
		"resetSnowflakeEventTableLogs",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) ResetSnowflakeOrganizationUsageMetrics() {
	_jsii_.InvokeVoid(
		i,
		"resetSnowflakeOrganizationUsageMetrics",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) ResetSnowflakeQueryHistoryLogs() {
	_jsii_.InvokeVoid(
		i,
		"resetSnowflakeQueryHistoryLogs",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) ResetSnowflakeSecurityLogs() {
	_jsii_.InvokeVoid(
		i,
		"resetSnowflakeSecurityLogs",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) ResetSnowflakeTaskHistoryLogs() {
	_jsii_.InvokeVoid(
		i,
		"resetSnowflakeTaskHistoryLogs",
		nil, // no parameters
	)
}

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (i *jsiiProxy_IntegrationSnowflakeAccountDataflowsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

