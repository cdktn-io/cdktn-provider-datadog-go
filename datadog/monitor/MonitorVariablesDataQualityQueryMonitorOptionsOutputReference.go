// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitor

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/monitor/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type MonitorVariablesDataQualityQueryMonitorOptionsOutputReference interface {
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
	ConsecutiveRuns() *float64
	SetConsecutiveRuns(val *float64)
	ConsecutiveRunsInput() *float64
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	CrontabOverride() *string
	SetCrontabOverride(val *string)
	CrontabOverrideInput() *string
	CustomSql() *string
	SetCustomSql(val *string)
	CustomSqlInput() *string
	CustomWhere() *string
	SetCustomWhere(val *string)
	CustomWhereInput() *string
	DetectionType() *string
	SetDetectionType(val *string)
	DetectionTypeInput() *string
	// Experimental.
	Fqn() *string
	GroupByColumns() *[]*string
	SetGroupByColumns(val *[]*string)
	GroupByColumnsInput() *[]*string
	InternalValue() *MonitorVariablesDataQualityQueryMonitorOptions
	SetInternalValue(val *MonitorVariablesDataQualityQueryMonitorOptions)
	ModelConfiguration() MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference
	ModelConfigurationInput() *MonitorVariablesDataQualityQueryMonitorOptionsModelConfiguration
	ModelTypeOverride() *string
	SetModelTypeOverride(val *string)
	ModelTypeOverrideInput() *string
	Sensitivity() *float64
	SetSensitivity(val *float64)
	SensitivityInput() *float64
	SourceToTargetConfig() MonitorVariablesDataQualityQueryMonitorOptionsSourceToTargetConfigOutputReference
	SourceToTargetConfigInput() *MonitorVariablesDataQualityQueryMonitorOptionsSourceToTargetConfig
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
	PutModelConfiguration(value *MonitorVariablesDataQualityQueryMonitorOptionsModelConfiguration)
	PutSourceToTargetConfig(value *MonitorVariablesDataQualityQueryMonitorOptionsSourceToTargetConfig)
	ResetConsecutiveRuns()
	ResetCrontabOverride()
	ResetCustomSql()
	ResetCustomWhere()
	ResetDetectionType()
	ResetGroupByColumns()
	ResetModelConfiguration()
	ResetModelTypeOverride()
	ResetSensitivity()
	ResetSourceToTargetConfig()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for MonitorVariablesDataQualityQueryMonitorOptionsOutputReference
type jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ConsecutiveRuns() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"consecutiveRuns",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ConsecutiveRunsInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"consecutiveRunsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) CrontabOverride() *string {
	var returns *string
	_jsii_.Get(
		j,
		"crontabOverride",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) CrontabOverrideInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"crontabOverrideInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) CustomSql() *string {
	var returns *string
	_jsii_.Get(
		j,
		"customSql",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) CustomSqlInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"customSqlInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) CustomWhere() *string {
	var returns *string
	_jsii_.Get(
		j,
		"customWhere",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) CustomWhereInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"customWhereInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) DetectionType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"detectionType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) DetectionTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"detectionTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) GroupByColumns() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"groupByColumns",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) GroupByColumnsInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"groupByColumnsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) InternalValue() *MonitorVariablesDataQualityQueryMonitorOptions {
	var returns *MonitorVariablesDataQualityQueryMonitorOptions
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ModelConfiguration() MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference {
	var returns MonitorVariablesDataQualityQueryMonitorOptionsModelConfigurationOutputReference
	_jsii_.Get(
		j,
		"modelConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ModelConfigurationInput() *MonitorVariablesDataQualityQueryMonitorOptionsModelConfiguration {
	var returns *MonitorVariablesDataQualityQueryMonitorOptionsModelConfiguration
	_jsii_.Get(
		j,
		"modelConfigurationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ModelTypeOverride() *string {
	var returns *string
	_jsii_.Get(
		j,
		"modelTypeOverride",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ModelTypeOverrideInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"modelTypeOverrideInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) Sensitivity() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"sensitivity",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) SensitivityInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"sensitivityInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) SourceToTargetConfig() MonitorVariablesDataQualityQueryMonitorOptionsSourceToTargetConfigOutputReference {
	var returns MonitorVariablesDataQualityQueryMonitorOptionsSourceToTargetConfigOutputReference
	_jsii_.Get(
		j,
		"sourceToTargetConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) SourceToTargetConfigInput() *MonitorVariablesDataQualityQueryMonitorOptionsSourceToTargetConfig {
	var returns *MonitorVariablesDataQualityQueryMonitorOptionsSourceToTargetConfig
	_jsii_.Get(
		j,
		"sourceToTargetConfigInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewMonitorVariablesDataQualityQueryMonitorOptionsOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) MonitorVariablesDataQualityQueryMonitorOptionsOutputReference {
	_init_.Initialize()

	if err := validateNewMonitorVariablesDataQualityQueryMonitorOptionsOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.monitor.MonitorVariablesDataQualityQueryMonitorOptionsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewMonitorVariablesDataQualityQueryMonitorOptionsOutputReference_Override(m MonitorVariablesDataQualityQueryMonitorOptionsOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.monitor.MonitorVariablesDataQualityQueryMonitorOptionsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		m,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference)SetConsecutiveRuns(val *float64) {
	if err := j.validateSetConsecutiveRunsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"consecutiveRuns",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference)SetCrontabOverride(val *string) {
	if err := j.validateSetCrontabOverrideParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"crontabOverride",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference)SetCustomSql(val *string) {
	if err := j.validateSetCustomSqlParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"customSql",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference)SetCustomWhere(val *string) {
	if err := j.validateSetCustomWhereParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"customWhere",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference)SetDetectionType(val *string) {
	if err := j.validateSetDetectionTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"detectionType",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference)SetGroupByColumns(val *[]*string) {
	if err := j.validateSetGroupByColumnsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"groupByColumns",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference)SetInternalValue(val *MonitorVariablesDataQualityQueryMonitorOptions) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference)SetModelTypeOverride(val *string) {
	if err := j.validateSetModelTypeOverrideParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"modelTypeOverride",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference)SetSensitivity(val *float64) {
	if err := j.validateSetSensitivityParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"sensitivity",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		m,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := m.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		m,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := m.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		m,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := m.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		m,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := m.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		m,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := m.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		m,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := m.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		m,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := m.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		m,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := m.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		m,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := m.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		m,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		m,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := m.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		m,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) PutModelConfiguration(value *MonitorVariablesDataQualityQueryMonitorOptionsModelConfiguration) {
	if err := m.validatePutModelConfigurationParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putModelConfiguration",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) PutSourceToTargetConfig(value *MonitorVariablesDataQualityQueryMonitorOptionsSourceToTargetConfig) {
	if err := m.validatePutSourceToTargetConfigParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putSourceToTargetConfig",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ResetConsecutiveRuns() {
	_jsii_.InvokeVoid(
		m,
		"resetConsecutiveRuns",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ResetCrontabOverride() {
	_jsii_.InvokeVoid(
		m,
		"resetCrontabOverride",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ResetCustomSql() {
	_jsii_.InvokeVoid(
		m,
		"resetCustomSql",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ResetCustomWhere() {
	_jsii_.InvokeVoid(
		m,
		"resetCustomWhere",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ResetDetectionType() {
	_jsii_.InvokeVoid(
		m,
		"resetDetectionType",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ResetGroupByColumns() {
	_jsii_.InvokeVoid(
		m,
		"resetGroupByColumns",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ResetModelConfiguration() {
	_jsii_.InvokeVoid(
		m,
		"resetModelConfiguration",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ResetModelTypeOverride() {
	_jsii_.InvokeVoid(
		m,
		"resetModelTypeOverride",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ResetSensitivity() {
	_jsii_.InvokeVoid(
		m,
		"resetSensitivity",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ResetSourceToTargetConfig() {
	_jsii_.InvokeVoid(
		m,
		"resetSourceToTargetConfig",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := m.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		m,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorVariablesDataQualityQueryMonitorOptionsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		m,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

