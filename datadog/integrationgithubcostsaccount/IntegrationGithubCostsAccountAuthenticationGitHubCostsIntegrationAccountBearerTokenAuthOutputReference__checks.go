// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build !no_runtime_type_checking

package integrationgithubcostsaccount

import (
	"fmt"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

func (i *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateGetAnyMapAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateGetBooleanAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateGetBooleanMapAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateGetListAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateGetNumberAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateGetNumberListAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateGetNumberMapAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateGetStringAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateGetStringMapAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateInterpolationForAttributeParameters(terraformAttribute *string) error {
	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateResolveParameters(context cdktn.IResolveContext) error {
	if context == nil {
		return fmt.Errorf("parameter context is required, but nil was provided")
	}

	return nil
}

func (j *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateSetAuthTypeParameters(val *string) error {
	if val == nil {
		return fmt.Errorf("parameter val is required, but nil was provided")
	}

	return nil
}

func (j *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateSetComplexObjectIndexParameters(val interface{}) error {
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

func (j *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateSetComplexObjectIsFromSetParameters(val *bool) error {
	if val == nil {
		return fmt.Errorf("parameter val is required, but nil was provided")
	}

	return nil
}

func (j *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateSetInternalValueParameters(val interface{}) error {
	switch val.(type) {
	case cdktn.IResolvable:
		// ok
	case *IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuth:
		val := val.(*IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuth)
		if err := _jsii_.ValidateStruct(val, func() string { return "parameter val" }); err != nil {
			return err
		}
	case IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuth:
		val_ := val.(IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuth)
		val := &val_
		if err := _jsii_.ValidateStruct(val, func() string { return "parameter val" }); err != nil {
			return err
		}
	default:
		if !_jsii_.IsAnonymousProxy(val) {
			return fmt.Errorf("parameter val must be one of the allowed types: cdktn.IResolvable, *IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuth; received %#v (a %T)", val, val)
		}
	}

	return nil
}

func (j *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateSetTerraformAttributeParameters(val *string) error {
	if val == nil {
		return fmt.Errorf("parameter val is required, but nil was provided")
	}

	return nil
}

func (j *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateSetTerraformResourceParameters(val cdktn.IInterpolatingParent) error {
	if val == nil {
		return fmt.Errorf("parameter val is required, but nil was provided")
	}

	return nil
}

func (j *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateSetTokenParameters(val *string) error {
	if val == nil {
		return fmt.Errorf("parameter val is required, but nil was provided")
	}

	return nil
}

func (j *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateSetTokenWoParameters(val *string) error {
	if val == nil {
		return fmt.Errorf("parameter val is required, but nil was provided")
	}

	return nil
}

func (j *jsiiProxy_IntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReference) validateSetTokenWoVersionParameters(val *string) error {
	if val == nil {
		return fmt.Errorf("parameter val is required, but nil was provided")
	}

	return nil
}

func validateNewIntegrationGithubCostsAccountAuthenticationGitHubCostsIntegrationAccountBearerTokenAuthOutputReferenceParameters(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) error {
	if terraformResource == nil {
		return fmt.Errorf("parameter terraformResource is required, but nil was provided")
	}

	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	return nil
}

