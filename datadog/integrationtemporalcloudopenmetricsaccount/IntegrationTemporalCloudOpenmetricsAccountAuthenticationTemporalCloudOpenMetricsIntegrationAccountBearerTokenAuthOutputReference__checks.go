// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build !no_runtime_type_checking

package integrationtemporalcloudopenmetricsaccount

import (
	"fmt"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateGetAnyMapAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateGetBooleanAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateGetBooleanMapAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateGetListAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateGetNumberAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateGetNumberListAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateGetNumberMapAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateGetStringAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateGetStringMapAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateInterpolationForAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateResolveParameters(context cdktn.IResolveContext) error {
	if context == nil {
		return fmt.Errorf("parameter context is required, but nil was provided")
	}

	return nil
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateSetAuthTypeParameters(val *string) error {
	if val == nil {
		return fmt.Errorf("parameter val is required, but nil was provided")
	}

	return nil
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateSetComplexObjectIndexParameters(val interface{}) error {
	switch val.(type) {
	case *string:
		// ok
	case string:
		// ok
	case *float64:
		// ok
	case float64:
		// ok
	case *int:
		// ok
	case int:
		// ok
	case *uint:
		// ok
	case uint:
		// ok
	case *int8:
		// ok
	case int8:
		// ok
	case *int16:
		// ok
	case int16:
		// ok
	case *int32:
		// ok
	case int32:
		// ok
	case *int64:
		// ok
	case int64:
		// ok
	case *uint8:
		// ok
	case uint8:
		// ok
	case *uint16:
		// ok
	case uint16:
		// ok
	case *uint32:
		// ok
	case uint32:
		// ok
	case *uint64:
		// ok
	case uint64:
		// ok
	default:
		return fmt.Errorf("parameter val must be one of the allowed types: *string, *float64; received %#v (a %T)", val, val)
	}

	return nil
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateSetComplexObjectIsFromSetParameters(val *bool) error {
	if val == nil {
		return fmt.Errorf("parameter val is required, but nil was provided")
	}

	return nil
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateSetInternalValueParameters(val interface{}) error {
	switch val.(type) {
	case cdktn.IResolvable:
		// ok
	case *IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuth:
		val := val.(*IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuth)
		if err := _jsii_.ValidateStruct(val, func() string { return "parameter val" }); err != nil {
			return err
		}
	case IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuth:
		val_ := val.(IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuth)
		val := &val_
		if err := _jsii_.ValidateStruct(val, func() string { return "parameter val" }); err != nil {
			return err
		}
	default:
		if !_jsii_.IsAnonymousProxy(val) {
			return fmt.Errorf("parameter val must be one of the allowed types: cdktn.IResolvable, *IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuth; received %#v (a %T)", val, val)
		}
	}

	return nil
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateSetTerraformAttributeParameters(val *string) error {
	if val == nil {
		return fmt.Errorf("parameter val is required, but nil was provided")
	}

	return nil
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateSetTerraformResourceParameters(val cdktn.IInterpolatingParent) error {
	if val == nil {
		return fmt.Errorf("parameter val is required, but nil was provided")
	}

	return nil
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateSetTokenParameters(val *string) error {
	if val == nil {
		return fmt.Errorf("parameter val is required, but nil was provided")
	}

	return nil
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateSetTokenWoParameters(val *string) error {
	if val == nil {
		return fmt.Errorf("parameter val is required, but nil was provided")
	}

	return nil
}

func (j *jsiiProxy_IntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReference) validateSetTokenWoVersionParameters(val *string) error {
	if val == nil {
		return fmt.Errorf("parameter val is required, but nil was provided")
	}

	return nil
}

func validateNewIntegrationTemporalCloudOpenmetricsAccountAuthenticationTemporalCloudOpenMetricsIntegrationAccountBearerTokenAuthOutputReferenceParameters(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) error {
	if terraformResource == nil {
		return fmt.Errorf("parameter terraformResource is required, but nil was provided")
	}

	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

