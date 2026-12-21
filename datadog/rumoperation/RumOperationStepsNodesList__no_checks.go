// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package rumoperation

// Building without runtime type checking enabled, so all the below just return nil

func (r *jsiiProxy_RumOperationStepsNodesList) validateAllWithMapKeyParameters(mapKeyAttributeName *string) error {
	return nil
}

func (r *jsiiProxy_RumOperationStepsNodesList) validateGetParameters(index *float64) error {
	return nil
}

func (r *jsiiProxy_RumOperationStepsNodesList) validateResolveParameters(context cdktn.IResolveContext) error {
	return nil
}

func (j *jsiiProxy_RumOperationStepsNodesList) validateSetInternalValueParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_RumOperationStepsNodesList) validateSetTerraformAttributeParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_RumOperationStepsNodesList) validateSetTerraformResourceParameters(val cdktn.IInterpolatingParent) error {
	return nil
}

func (j *jsiiProxy_RumOperationStepsNodesList) validateSetWrapsSetParameters(val *bool) error {
	return nil
}

func validateNewRumOperationStepsNodesListParameters(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, wrapsSet *bool) error {
	return nil
}

