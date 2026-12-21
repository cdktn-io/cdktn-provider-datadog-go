// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package actionexecutionpolicy

// Building without runtime type checking enabled, so all the below just return nil

func (a *jsiiProxy_ActionExecutionPolicyTargetList) validateAllWithMapKeyParameters(mapKeyAttributeName *string) error {
	return nil
}

func (a *jsiiProxy_ActionExecutionPolicyTargetList) validateGetParameters(index *float64) error {
	return nil
}

func (a *jsiiProxy_ActionExecutionPolicyTargetList) validateResolveParameters(context cdktn.IResolveContext) error {
	return nil
}

func (j *jsiiProxy_ActionExecutionPolicyTargetList) validateSetInternalValueParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_ActionExecutionPolicyTargetList) validateSetTerraformAttributeParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_ActionExecutionPolicyTargetList) validateSetTerraformResourceParameters(val cdktn.IInterpolatingParent) error {
	return nil
}

func (j *jsiiProxy_ActionExecutionPolicyTargetList) validateSetWrapsSetParameters(val *bool) error {
	return nil
}

func validateNewActionExecutionPolicyTargetListParameters(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, wrapsSet *bool) error {
	return nil
}

