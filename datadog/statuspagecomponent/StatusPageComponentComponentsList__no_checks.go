// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package statuspagecomponent

// Building without runtime type checking enabled, so all the below just return nil

func (s *jsiiProxy_StatusPageComponentComponentsList) validateAllWithMapKeyParameters(mapKeyAttributeName *string) error {
	return nil
}

func (s *jsiiProxy_StatusPageComponentComponentsList) validateGetParameters(index *float64) error {
	return nil
}

func (s *jsiiProxy_StatusPageComponentComponentsList) validateResolveParameters(context cdktn.IResolveContext) error {
	return nil
}

func (j *jsiiProxy_StatusPageComponentComponentsList) validateSetInternalValueParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_StatusPageComponentComponentsList) validateSetTerraformAttributeParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_StatusPageComponentComponentsList) validateSetTerraformResourceParameters(val cdktn.IInterpolatingParent) error {
	return nil
}

func (j *jsiiProxy_StatusPageComponentComponentsList) validateSetWrapsSetParameters(val *bool) error {
	return nil
}

func validateNewStatusPageComponentComponentsListParameters(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, wrapsSet *bool) error {
	return nil
}

