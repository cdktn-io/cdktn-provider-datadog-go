// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package featureflag

// Building without runtime type checking enabled, so all the below just return nil

func (f *jsiiProxy_FeatureFlagVariantsMap) validateGetParameters(key *string) error {
	return nil
}

func (f *jsiiProxy_FeatureFlagVariantsMap) validateInterpolationForAttributeParameters(property *string) error {
	return nil
}

func (f *jsiiProxy_FeatureFlagVariantsMap) validateResolveParameters(context cdktn.IResolveContext) error {
	return nil
}

func (j *jsiiProxy_FeatureFlagVariantsMap) validateSetInternalValueParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_FeatureFlagVariantsMap) validateSetTerraformAttributeParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_FeatureFlagVariantsMap) validateSetTerraformResourceParameters(val cdktn.IInterpolatingParent) error {
	return nil
}

func validateNewFeatureFlagVariantsMapParameters(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) error {
	return nil
}

