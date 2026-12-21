// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package derivedmetric

// Building without runtime type checking enabled, so all the below just return nil

func (d *jsiiProxy_DerivedMetricDefinitionQueriesList) validateAllWithMapKeyParameters(mapKeyAttributeName *string) error {
	return nil
}

func (d *jsiiProxy_DerivedMetricDefinitionQueriesList) validateGetParameters(index *float64) error {
	return nil
}

func (d *jsiiProxy_DerivedMetricDefinitionQueriesList) validateResolveParameters(context cdktn.IResolveContext) error {
	return nil
}

func (j *jsiiProxy_DerivedMetricDefinitionQueriesList) validateSetInternalValueParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_DerivedMetricDefinitionQueriesList) validateSetTerraformAttributeParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_DerivedMetricDefinitionQueriesList) validateSetTerraformResourceParameters(val cdktn.IInterpolatingParent) error {
	return nil
}

func (j *jsiiProxy_DerivedMetricDefinitionQueriesList) validateSetWrapsSetParameters(val *bool) error {
	return nil
}

func validateNewDerivedMetricDefinitionQueriesListParameters(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, wrapsSet *bool) error {
	return nil
}

