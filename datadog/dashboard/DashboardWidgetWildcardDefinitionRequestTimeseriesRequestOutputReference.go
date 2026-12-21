// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboard

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/dashboard/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference interface {
	cdktn.ComplexObject
	ApmQuery() DashboardWidgetChangeDefinitionRequestApmQueryOutputReference
	ApmQueryInput() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestApmQuery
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
	DisplayType() *string
	SetDisplayType(val *string)
	DisplayTypeInput() *string
	Formula() DashboardWidgetChangeDefinitionRequestFormulaList
	FormulaInput() interface{}
	// Experimental.
	Fqn() *string
	InternalValue() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequest
	SetInternalValue(val *DashboardWidgetWildcardDefinitionRequestTimeseriesRequest)
	LogQuery() DashboardWidgetChangeDefinitionRequestApmQueryOutputReference
	LogQueryInput() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestLogQuery
	ProcessQuery() DashboardWidgetChangeDefinitionRequestProcessQueryOutputReference
	ProcessQueryInput() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestProcessQuery
	Q() *string
	SetQ(val *string)
	QInput() *string
	Query() DashboardWidgetChangeDefinitionRequestQueryList
	QueryInput() interface{}
	RumQuery() DashboardWidgetChangeDefinitionRequestApmQueryOutputReference
	RumQueryInput() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestRumQuery
	SecurityQuery() DashboardWidgetChangeDefinitionRequestApmQueryOutputReference
	SecurityQueryInput() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestSecurityQuery
	Sort() DashboardWidgetToplistDefinitionRequestSortOutputReference
	SortInput() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestSort
	Style() DashboardWidgetHeatmapDefinitionRequestStyleOutputReference
	StyleInput() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestStyle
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
	PutApmQuery(value *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestApmQuery)
	PutFormula(value interface{})
	PutLogQuery(value *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestLogQuery)
	PutProcessQuery(value *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestProcessQuery)
	PutQuery(value interface{})
	PutRumQuery(value *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestRumQuery)
	PutSecurityQuery(value *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestSecurityQuery)
	PutSort(value *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestSort)
	PutStyle(value *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestStyle)
	ResetApmQuery()
	ResetDisplayType()
	ResetFormula()
	ResetLogQuery()
	ResetProcessQuery()
	ResetQ()
	ResetQuery()
	ResetRumQuery()
	ResetSecurityQuery()
	ResetSort()
	ResetStyle()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference
type jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ApmQuery() DashboardWidgetChangeDefinitionRequestApmQueryOutputReference {
	var returns DashboardWidgetChangeDefinitionRequestApmQueryOutputReference
	_jsii_.Get(
		j,
		"apmQuery",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ApmQueryInput() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestApmQuery {
	var returns *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestApmQuery
	_jsii_.Get(
		j,
		"apmQueryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) DisplayType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"displayType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) DisplayTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"displayTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) Formula() DashboardWidgetChangeDefinitionRequestFormulaList {
	var returns DashboardWidgetChangeDefinitionRequestFormulaList
	_jsii_.Get(
		j,
		"formula",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) FormulaInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"formulaInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) InternalValue() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequest {
	var returns *DashboardWidgetWildcardDefinitionRequestTimeseriesRequest
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) LogQuery() DashboardWidgetChangeDefinitionRequestApmQueryOutputReference {
	var returns DashboardWidgetChangeDefinitionRequestApmQueryOutputReference
	_jsii_.Get(
		j,
		"logQuery",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) LogQueryInput() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestLogQuery {
	var returns *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestLogQuery
	_jsii_.Get(
		j,
		"logQueryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ProcessQuery() DashboardWidgetChangeDefinitionRequestProcessQueryOutputReference {
	var returns DashboardWidgetChangeDefinitionRequestProcessQueryOutputReference
	_jsii_.Get(
		j,
		"processQuery",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ProcessQueryInput() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestProcessQuery {
	var returns *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestProcessQuery
	_jsii_.Get(
		j,
		"processQueryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) Q() *string {
	var returns *string
	_jsii_.Get(
		j,
		"q",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) QInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"qInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) Query() DashboardWidgetChangeDefinitionRequestQueryList {
	var returns DashboardWidgetChangeDefinitionRequestQueryList
	_jsii_.Get(
		j,
		"query",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) QueryInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"queryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) RumQuery() DashboardWidgetChangeDefinitionRequestApmQueryOutputReference {
	var returns DashboardWidgetChangeDefinitionRequestApmQueryOutputReference
	_jsii_.Get(
		j,
		"rumQuery",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) RumQueryInput() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestRumQuery {
	var returns *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestRumQuery
	_jsii_.Get(
		j,
		"rumQueryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) SecurityQuery() DashboardWidgetChangeDefinitionRequestApmQueryOutputReference {
	var returns DashboardWidgetChangeDefinitionRequestApmQueryOutputReference
	_jsii_.Get(
		j,
		"securityQuery",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) SecurityQueryInput() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestSecurityQuery {
	var returns *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestSecurityQuery
	_jsii_.Get(
		j,
		"securityQueryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) Sort() DashboardWidgetToplistDefinitionRequestSortOutputReference {
	var returns DashboardWidgetToplistDefinitionRequestSortOutputReference
	_jsii_.Get(
		j,
		"sort",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) SortInput() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestSort {
	var returns *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestSort
	_jsii_.Get(
		j,
		"sortInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) Style() DashboardWidgetHeatmapDefinitionRequestStyleOutputReference {
	var returns DashboardWidgetHeatmapDefinitionRequestStyleOutputReference
	_jsii_.Get(
		j,
		"style",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) StyleInput() *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestStyle {
	var returns *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestStyle
	_jsii_.Get(
		j,
		"styleInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewDashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference {
	_init_.Initialize()

	if err := validateNewDashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.dashboard.DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewDashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference_Override(d DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.dashboard.DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		d,
	)
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference)SetDisplayType(val *string) {
	if err := j.validateSetDisplayTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"displayType",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference)SetInternalValue(val *DashboardWidgetWildcardDefinitionRequestTimeseriesRequest) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference)SetQ(val *string) {
	if err := j.validateSetQParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"q",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) PutApmQuery(value *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestApmQuery) {
	if err := d.validatePutApmQueryParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putApmQuery",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) PutFormula(value interface{}) {
	if err := d.validatePutFormulaParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putFormula",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) PutLogQuery(value *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestLogQuery) {
	if err := d.validatePutLogQueryParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putLogQuery",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) PutProcessQuery(value *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestProcessQuery) {
	if err := d.validatePutProcessQueryParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putProcessQuery",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) PutQuery(value interface{}) {
	if err := d.validatePutQueryParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putQuery",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) PutRumQuery(value *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestRumQuery) {
	if err := d.validatePutRumQueryParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putRumQuery",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) PutSecurityQuery(value *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestSecurityQuery) {
	if err := d.validatePutSecurityQueryParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putSecurityQuery",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) PutSort(value *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestSort) {
	if err := d.validatePutSortParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putSort",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) PutStyle(value *DashboardWidgetWildcardDefinitionRequestTimeseriesRequestStyle) {
	if err := d.validatePutStyleParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putStyle",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ResetApmQuery() {
	_jsii_.InvokeVoid(
		d,
		"resetApmQuery",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ResetDisplayType() {
	_jsii_.InvokeVoid(
		d,
		"resetDisplayType",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ResetFormula() {
	_jsii_.InvokeVoid(
		d,
		"resetFormula",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ResetLogQuery() {
	_jsii_.InvokeVoid(
		d,
		"resetLogQuery",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ResetProcessQuery() {
	_jsii_.InvokeVoid(
		d,
		"resetProcessQuery",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ResetQ() {
	_jsii_.InvokeVoid(
		d,
		"resetQ",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ResetQuery() {
	_jsii_.InvokeVoid(
		d,
		"resetQuery",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ResetRumQuery() {
	_jsii_.InvokeVoid(
		d,
		"resetRumQuery",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ResetSecurityQuery() {
	_jsii_.InvokeVoid(
		d,
		"resetSecurityQuery",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ResetSort() {
	_jsii_.InvokeVoid(
		d,
		"resetSort",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ResetStyle() {
	_jsii_.InvokeVoid(
		d,
		"resetStyle",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (d *jsiiProxy_DashboardWidgetWildcardDefinitionRequestTimeseriesRequestOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

