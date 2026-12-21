// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package rumoperation

// Building without runtime type checking enabled, so all the below just return nil

func (r *jsiiProxy_RumOperation) validateAddDependsOnParameters(dependency cdktn.ITerraformDependable) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateAddMoveTargetParameters(moveTarget *string) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateAddOverrideParameters(path *string, value interface{}) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateGetAnyMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateGetBooleanAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateGetBooleanMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateGetListAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateGetNumberAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateGetNumberListAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateGetNumberMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateGetStringAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateGetStringMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateImportFromParameters(id *string) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateInstanceFqnParameters(key interface{}) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateInterpolationForAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateMarkWriteOnlyAttributeParameters(value interface{}) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateMoveFromIdParameters(id *string) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateMoveToParameters(moveTarget *string, index interface{}) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateMoveToIdParameters(id *string) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateOverrideLogicalIdParameters(newLogicalId *string) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validatePutStepsParameters(value interface{}) error {
	return nil
}

func (r *jsiiProxy_RumOperation) validateRegisterProviderFeatureUsageParameters(feature cdktn.ProviderFeature) error {
	return nil
}

func validateRumOperation_GenerateConfigForImportParameters(scope constructs.Construct, importToId *string, importFromId *string) error {
	return nil
}

func validateRumOperation_IsConstructParameters(x interface{}) error {
	return nil
}

func validateRumOperation_IsTerraformElementParameters(x interface{}) error {
	return nil
}

func validateRumOperation_IsTerraformResourceParameters(x interface{}) error {
	return nil
}

func (j *jsiiProxy_RumOperation) validateSetApplicationIdParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_RumOperation) validateSetCategoryParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_RumOperation) validateSetConnectionParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_RumOperation) validateSetCountParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_RumOperation) validateSetDescriptionParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_RumOperation) validateSetDisplayNameParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_RumOperation) validateSetLifecycleParameters(val *cdktn.TerraformResourceLifecycle) error {
	return nil
}

func (j *jsiiProxy_RumOperation) validateSetNameParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_RumOperation) validateSetProvisionersParameters(val *[]interface{}) error {
	return nil
}

func (j *jsiiProxy_RumOperation) validateSetTagsParameters(val *[]*string) error {
	return nil
}

func validateNewRumOperationParameters(scope constructs.Construct, id *string, config *RumOperationConfig) error {
	return nil
}

