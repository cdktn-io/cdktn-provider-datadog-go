// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventpipeline

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/jsii"

	"github.com/cdktn-io/cdktn-provider-datadog-go/datadog/v18/eventpipeline/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type EventPipelineProcessorsOutputReference interface {
	cdktn.ComplexObject
	AggregationKeyProcessor() EventPipelineProcessorsAggregationKeyProcessorOutputReference
	AggregationKeyProcessorInput() interface{}
	ArithmeticProcessor() EventPipelineProcessorsArithmeticProcessorOutputReference
	ArithmeticProcessorInput() interface{}
	AttributeRemapper() EventPipelineProcessorsAttributeRemapperOutputReference
	AttributeRemapperInput() interface{}
	CategoryProcessor() EventPipelineProcessorsCategoryProcessorOutputReference
	CategoryProcessorInput() interface{}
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
	DateRemapper() EventPipelineProcessorsDateRemapperOutputReference
	DateRemapperInput() interface{}
	// Experimental.
	Fqn() *string
	GrokParser() EventPipelineProcessorsGrokParserOutputReference
	GrokParserInput() interface{}
	InternalValue() interface{}
	SetInternalValue(val interface{})
	LookupProcessor() EventPipelineProcessorsLookupProcessorOutputReference
	LookupProcessorInput() interface{}
	ReferenceTableLookupProcessor() EventPipelineProcessorsReferenceTableLookupProcessorOutputReference
	ReferenceTableLookupProcessorInput() interface{}
	ServiceRemapper() EventPipelineProcessorsDateRemapperOutputReference
	ServiceRemapperInput() interface{}
	StatusRemapper() EventPipelineProcessorsDateRemapperOutputReference
	StatusRemapperInput() interface{}
	StringBuilderProcessor() EventPipelineProcessorsStringBuilderProcessorOutputReference
	StringBuilderProcessorInput() interface{}
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	VrlProcessor() EventPipelineProcessorsVrlProcessorOutputReference
	VrlProcessorInput() interface{}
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
	PutAggregationKeyProcessor(value *EventPipelineProcessorsAggregationKeyProcessor)
	PutArithmeticProcessor(value *EventPipelineProcessorsArithmeticProcessor)
	PutAttributeRemapper(value *EventPipelineProcessorsAttributeRemapper)
	PutCategoryProcessor(value *EventPipelineProcessorsCategoryProcessor)
	PutDateRemapper(value *EventPipelineProcessorsDateRemapper)
	PutGrokParser(value *EventPipelineProcessorsGrokParser)
	PutLookupProcessor(value *EventPipelineProcessorsLookupProcessor)
	PutReferenceTableLookupProcessor(value *EventPipelineProcessorsReferenceTableLookupProcessor)
	PutServiceRemapper(value *EventPipelineProcessorsServiceRemapper)
	PutStatusRemapper(value *EventPipelineProcessorsStatusRemapper)
	PutStringBuilderProcessor(value *EventPipelineProcessorsStringBuilderProcessor)
	PutVrlProcessor(value *EventPipelineProcessorsVrlProcessor)
	ResetAggregationKeyProcessor()
	ResetArithmeticProcessor()
	ResetAttributeRemapper()
	ResetCategoryProcessor()
	ResetDateRemapper()
	ResetGrokParser()
	ResetLookupProcessor()
	ResetReferenceTableLookupProcessor()
	ResetServiceRemapper()
	ResetStatusRemapper()
	ResetStringBuilderProcessor()
	ResetVrlProcessor()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for EventPipelineProcessorsOutputReference
type jsiiProxy_EventPipelineProcessorsOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) AggregationKeyProcessor() EventPipelineProcessorsAggregationKeyProcessorOutputReference {
	var returns EventPipelineProcessorsAggregationKeyProcessorOutputReference
	_jsii_.Get(
		j,
		"aggregationKeyProcessor",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) AggregationKeyProcessorInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"aggregationKeyProcessorInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) ArithmeticProcessor() EventPipelineProcessorsArithmeticProcessorOutputReference {
	var returns EventPipelineProcessorsArithmeticProcessorOutputReference
	_jsii_.Get(
		j,
		"arithmeticProcessor",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) ArithmeticProcessorInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"arithmeticProcessorInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) AttributeRemapper() EventPipelineProcessorsAttributeRemapperOutputReference {
	var returns EventPipelineProcessorsAttributeRemapperOutputReference
	_jsii_.Get(
		j,
		"attributeRemapper",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) AttributeRemapperInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"attributeRemapperInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) CategoryProcessor() EventPipelineProcessorsCategoryProcessorOutputReference {
	var returns EventPipelineProcessorsCategoryProcessorOutputReference
	_jsii_.Get(
		j,
		"categoryProcessor",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) CategoryProcessorInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"categoryProcessorInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) DateRemapper() EventPipelineProcessorsDateRemapperOutputReference {
	var returns EventPipelineProcessorsDateRemapperOutputReference
	_jsii_.Get(
		j,
		"dateRemapper",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) DateRemapperInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"dateRemapperInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) GrokParser() EventPipelineProcessorsGrokParserOutputReference {
	var returns EventPipelineProcessorsGrokParserOutputReference
	_jsii_.Get(
		j,
		"grokParser",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) GrokParserInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"grokParserInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) LookupProcessor() EventPipelineProcessorsLookupProcessorOutputReference {
	var returns EventPipelineProcessorsLookupProcessorOutputReference
	_jsii_.Get(
		j,
		"lookupProcessor",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) LookupProcessorInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"lookupProcessorInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) ReferenceTableLookupProcessor() EventPipelineProcessorsReferenceTableLookupProcessorOutputReference {
	var returns EventPipelineProcessorsReferenceTableLookupProcessorOutputReference
	_jsii_.Get(
		j,
		"referenceTableLookupProcessor",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) ReferenceTableLookupProcessorInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"referenceTableLookupProcessorInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) ServiceRemapper() EventPipelineProcessorsDateRemapperOutputReference {
	var returns EventPipelineProcessorsDateRemapperOutputReference
	_jsii_.Get(
		j,
		"serviceRemapper",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) ServiceRemapperInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"serviceRemapperInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) StatusRemapper() EventPipelineProcessorsDateRemapperOutputReference {
	var returns EventPipelineProcessorsDateRemapperOutputReference
	_jsii_.Get(
		j,
		"statusRemapper",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) StatusRemapperInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"statusRemapperInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) StringBuilderProcessor() EventPipelineProcessorsStringBuilderProcessorOutputReference {
	var returns EventPipelineProcessorsStringBuilderProcessorOutputReference
	_jsii_.Get(
		j,
		"stringBuilderProcessor",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) StringBuilderProcessorInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"stringBuilderProcessorInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) VrlProcessor() EventPipelineProcessorsVrlProcessorOutputReference {
	var returns EventPipelineProcessorsVrlProcessorOutputReference
	_jsii_.Get(
		j,
		"vrlProcessor",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference) VrlProcessorInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"vrlProcessorInput",
		&returns,
	)
	return returns
}


func NewEventPipelineProcessorsOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) EventPipelineProcessorsOutputReference {
	_init_.Initialize()

	if err := validateNewEventPipelineProcessorsOutputReferenceParameters(terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet); err != nil {
		panic(err)
	}
	j := jsiiProxy_EventPipelineProcessorsOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-datadog.eventPipeline.EventPipelineProcessorsOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		&j,
	)

	return &j
}

func NewEventPipelineProcessorsOutputReference_Override(e EventPipelineProcessorsOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-datadog.eventPipeline.EventPipelineProcessorsOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		e,
	)
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_EventPipelineProcessorsOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		e,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := e.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		e,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := e.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		e,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := e.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		e,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := e.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		e,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := e.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		e,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := e.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		e,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := e.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		e,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := e.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		e,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := e.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		e,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		e,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := e.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		e,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) PutAggregationKeyProcessor(value *EventPipelineProcessorsAggregationKeyProcessor) {
	if err := e.validatePutAggregationKeyProcessorParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		e,
		"putAggregationKeyProcessor",
		[]interface{}{value},
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) PutArithmeticProcessor(value *EventPipelineProcessorsArithmeticProcessor) {
	if err := e.validatePutArithmeticProcessorParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		e,
		"putArithmeticProcessor",
		[]interface{}{value},
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) PutAttributeRemapper(value *EventPipelineProcessorsAttributeRemapper) {
	if err := e.validatePutAttributeRemapperParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		e,
		"putAttributeRemapper",
		[]interface{}{value},
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) PutCategoryProcessor(value *EventPipelineProcessorsCategoryProcessor) {
	if err := e.validatePutCategoryProcessorParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		e,
		"putCategoryProcessor",
		[]interface{}{value},
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) PutDateRemapper(value *EventPipelineProcessorsDateRemapper) {
	if err := e.validatePutDateRemapperParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		e,
		"putDateRemapper",
		[]interface{}{value},
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) PutGrokParser(value *EventPipelineProcessorsGrokParser) {
	if err := e.validatePutGrokParserParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		e,
		"putGrokParser",
		[]interface{}{value},
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) PutLookupProcessor(value *EventPipelineProcessorsLookupProcessor) {
	if err := e.validatePutLookupProcessorParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		e,
		"putLookupProcessor",
		[]interface{}{value},
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) PutReferenceTableLookupProcessor(value *EventPipelineProcessorsReferenceTableLookupProcessor) {
	if err := e.validatePutReferenceTableLookupProcessorParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		e,
		"putReferenceTableLookupProcessor",
		[]interface{}{value},
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) PutServiceRemapper(value *EventPipelineProcessorsServiceRemapper) {
	if err := e.validatePutServiceRemapperParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		e,
		"putServiceRemapper",
		[]interface{}{value},
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) PutStatusRemapper(value *EventPipelineProcessorsStatusRemapper) {
	if err := e.validatePutStatusRemapperParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		e,
		"putStatusRemapper",
		[]interface{}{value},
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) PutStringBuilderProcessor(value *EventPipelineProcessorsStringBuilderProcessor) {
	if err := e.validatePutStringBuilderProcessorParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		e,
		"putStringBuilderProcessor",
		[]interface{}{value},
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) PutVrlProcessor(value *EventPipelineProcessorsVrlProcessor) {
	if err := e.validatePutVrlProcessorParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		e,
		"putVrlProcessor",
		[]interface{}{value},
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) ResetAggregationKeyProcessor() {
	_jsii_.InvokeVoid(
		e,
		"resetAggregationKeyProcessor",
		nil, // no parameters
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) ResetArithmeticProcessor() {
	_jsii_.InvokeVoid(
		e,
		"resetArithmeticProcessor",
		nil, // no parameters
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) ResetAttributeRemapper() {
	_jsii_.InvokeVoid(
		e,
		"resetAttributeRemapper",
		nil, // no parameters
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) ResetCategoryProcessor() {
	_jsii_.InvokeVoid(
		e,
		"resetCategoryProcessor",
		nil, // no parameters
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) ResetDateRemapper() {
	_jsii_.InvokeVoid(
		e,
		"resetDateRemapper",
		nil, // no parameters
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) ResetGrokParser() {
	_jsii_.InvokeVoid(
		e,
		"resetGrokParser",
		nil, // no parameters
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) ResetLookupProcessor() {
	_jsii_.InvokeVoid(
		e,
		"resetLookupProcessor",
		nil, // no parameters
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) ResetReferenceTableLookupProcessor() {
	_jsii_.InvokeVoid(
		e,
		"resetReferenceTableLookupProcessor",
		nil, // no parameters
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) ResetServiceRemapper() {
	_jsii_.InvokeVoid(
		e,
		"resetServiceRemapper",
		nil, // no parameters
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) ResetStatusRemapper() {
	_jsii_.InvokeVoid(
		e,
		"resetStatusRemapper",
		nil, // no parameters
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) ResetStringBuilderProcessor() {
	_jsii_.InvokeVoid(
		e,
		"resetStringBuilderProcessor",
		nil, // no parameters
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) ResetVrlProcessor() {
	_jsii_.InvokeVoid(
		e,
		"resetVrlProcessor",
		nil, // no parameters
	)
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := e.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		e,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (e *jsiiProxy_EventPipelineProcessorsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		e,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

