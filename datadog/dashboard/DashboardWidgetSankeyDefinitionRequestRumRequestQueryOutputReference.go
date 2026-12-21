// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/dashboard/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference interface {
	cdktn.ComplexObject
	AudienceFilters() DashboardWidgetCohortDefinitionRequestQueryFiltersAudienceFiltersOutputReference
	AudienceFiltersInput() *DashboardWidgetSankeyDefinitionRequestRumRequestQueryAudienceFilters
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
	DataSource() *string
	SetDataSource(val *string)
	DataSourceInput() *string
	EntriesPerStep() *float64
	SetEntriesPerStep(val *float64)
	EntriesPerStepInput() *float64
	// Experimental.
	Fqn() *string
	InternalValue() *DashboardWidgetSankeyDefinitionRequestRumRequestQuery
	SetInternalValue(val *DashboardWidgetSankeyDefinitionRequestRumRequestQuery)
	JoinKeys() DashboardWidgetSankeyDefinitionRequestRumRequestQueryJoinKeysOutputReference
	JoinKeysInput() *DashboardWidgetSankeyDefinitionRequestRumRequestQueryJoinKeys
	Mode() *string
	SetMode(val *string)
	ModeInput() *string
	NumberOfSteps() *float64
	SetNumberOfSteps(val *float64)
	NumberOfStepsInput() *float64
	Occurrence() DashboardWidgetSankeyDefinitionRequestRumRequestQueryOccurrenceOutputReference
	OccurrenceInput() *DashboardWidgetSankeyDefinitionRequestRumRequestQueryOccurrence
	QueryString() *string
	SetQueryString(val *string)
	QueryStringInput() *string
	Source() *string
	SetSource(val *string)
	SourceInput() *string
	SubqueryId() *string
	SetSubqueryId(val *string)
	SubqueryIdInput() *string
	Target() *string
	SetTarget(val *string)
	TargetInput() *string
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
	PutAudienceFilters(value *DashboardWidgetSankeyDefinitionRequestRumRequestQueryAudienceFilters)
	PutJoinKeys(value *DashboardWidgetSankeyDefinitionRequestRumRequestQueryJoinKeys)
	PutOccurrence(value *DashboardWidgetSankeyDefinitionRequestRumRequestQueryOccurrence)
	ResetAudienceFilters()
	ResetEntriesPerStep()
	ResetJoinKeys()
	ResetNumberOfSteps()
	ResetOccurrence()
	ResetSource()
	ResetSubqueryId()
	ResetTarget()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference
type jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) AudienceFilters() DashboardWidgetCohortDefinitionRequestQueryFiltersAudienceFiltersOutputReference {
	var returns DashboardWidgetCohortDefinitionRequestQueryFiltersAudienceFiltersOutputReference
	_jsii_.Get(
		j,
		"audienceFilters",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) AudienceFiltersInput() *DashboardWidgetSankeyDefinitionRequestRumRequestQueryAudienceFilters {
	var returns *DashboardWidgetSankeyDefinitionRequestRumRequestQueryAudienceFilters
	_jsii_.Get(
		j,
		"audienceFiltersInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) DataSource() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dataSource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) DataSourceInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dataSourceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) EntriesPerStep() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"entriesPerStep",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) EntriesPerStepInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"entriesPerStepInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) InternalValue() *DashboardWidgetSankeyDefinitionRequestRumRequestQuery {
	var returns *DashboardWidgetSankeyDefinitionRequestRumRequestQuery
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) JoinKeys() DashboardWidgetSankeyDefinitionRequestRumRequestQueryJoinKeysOutputReference {
	var returns DashboardWidgetSankeyDefinitionRequestRumRequestQueryJoinKeysOutputReference
	_jsii_.Get(
		j,
		"joinKeys",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) JoinKeysInput() *DashboardWidgetSankeyDefinitionRequestRumRequestQueryJoinKeys {
	var returns *DashboardWidgetSankeyDefinitionRequestRumRequestQueryJoinKeys
	_jsii_.Get(
		j,
		"joinKeysInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) Mode() *string {
	var returns *string
	_jsii_.Get(
		j,
		"mode",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) ModeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"modeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) NumberOfSteps() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"numberOfSteps",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) NumberOfStepsInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"numberOfStepsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) Occurrence() DashboardWidgetSankeyDefinitionRequestRumRequestQueryOccurrenceOutputReference {
	var returns DashboardWidgetSankeyDefinitionRequestRumRequestQueryOccurrenceOutputReference
	_jsii_.Get(
		j,
		"occurrence",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) OccurrenceInput() *DashboardWidgetSankeyDefinitionRequestRumRequestQueryOccurrence {
	var returns *DashboardWidgetSankeyDefinitionRequestRumRequestQueryOccurrence
	_jsii_.Get(
		j,
		"occurrenceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) QueryString() *string {
	var returns *string
	_jsii_.Get(
		j,
		"queryString",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) QueryStringInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"queryStringInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) Source() *string {
	var returns *string
	_jsii_.Get(
		j,
		"source",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) SourceInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sourceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) SubqueryId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"subqueryId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) SubqueryIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"subqueryIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) Target() *string {
	var returns *string
	_jsii_.Get(
		j,
		"target",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) TargetInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"targetInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewDashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference {
	_init_.Initialize()

	if err := validateNewDashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.dashboard.DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewDashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference_Override(d DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.dashboard.DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		d,
	)
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference)SetDataSource(val *string) {
	if err := j.validateSetDataSourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"dataSource",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference)SetEntriesPerStep(val *float64) {
	if err := j.validateSetEntriesPerStepParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"entriesPerStep",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference)SetInternalValue(val *DashboardWidgetSankeyDefinitionRequestRumRequestQuery) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference)SetMode(val *string) {
	if err := j.validateSetModeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"mode",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference)SetNumberOfSteps(val *float64) {
	if err := j.validateSetNumberOfStepsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"numberOfSteps",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference)SetQueryString(val *string) {
	if err := j.validateSetQueryStringParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"queryString",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference)SetSource(val *string) {
	if err := j.validateSetSourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"source",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference)SetSubqueryId(val *string) {
	if err := j.validateSetSubqueryIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"subqueryId",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference)SetTarget(val *string) {
	if err := j.validateSetTargetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"target",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := d.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := d.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := d.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		d,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := d.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		d,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := d.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		d,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := d.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		d,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := d.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		d,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := d.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		d,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := d.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		d,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := d.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) PutAudienceFilters(value *DashboardWidgetSankeyDefinitionRequestRumRequestQueryAudienceFilters) {
	if err := d.validatePutAudienceFiltersParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putAudienceFilters",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) PutJoinKeys(value *DashboardWidgetSankeyDefinitionRequestRumRequestQueryJoinKeys) {
	if err := d.validatePutJoinKeysParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putJoinKeys",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) PutOccurrence(value *DashboardWidgetSankeyDefinitionRequestRumRequestQueryOccurrence) {
	if err := d.validatePutOccurrenceParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putOccurrence",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) ResetAudienceFilters() {
	_jsii_.InvokeVoid(
		d,
		"resetAudienceFilters",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) ResetEntriesPerStep() {
	_jsii_.InvokeVoid(
		d,
		"resetEntriesPerStep",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) ResetJoinKeys() {
	_jsii_.InvokeVoid(
		d,
		"resetJoinKeys",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) ResetNumberOfSteps() {
	_jsii_.InvokeVoid(
		d,
		"resetNumberOfSteps",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) ResetOccurrence() {
	_jsii_.InvokeVoid(
		d,
		"resetOccurrence",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) ResetSource() {
	_jsii_.InvokeVoid(
		d,
		"resetSource",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) ResetSubqueryId() {
	_jsii_.InvokeVoid(
		d,
		"resetSubqueryId",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) ResetTarget() {
	_jsii_.InvokeVoid(
		d,
		"resetTarget",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := d.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		d,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetSankeyDefinitionRequestRumRequestQueryOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

