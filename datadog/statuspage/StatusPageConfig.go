// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package statuspage

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type StatusPageConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// The subdomain prefix used to build the status page's URL.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page#domain_prefix StatusPage#domain_prefix}
	DomainPrefix *string `field:"required" json:"domainPrefix" yaml:"domainPrefix"`
	// The name of the status page.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page#name StatusPage#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The type of the status page.
	//
	// Valid values are: public, internal, private. Private pages are only accessible to users allowed by the page's email access policies, managed with `datadog_status_page_email_access_policy`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page#type StatusPage#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// How component statuses are visualized on the page. Valid values are: bars_and_uptime_percentage, bars_only, component_name_only.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page#visualization_type StatusPage#visualization_type}
	VisualizationType *string `field:"required" json:"visualizationType" yaml:"visualizationType"`
	// The company logo displayed on the status page.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page#company_logo StatusPage#company_logo}
	CompanyLogo *string `field:"optional" json:"companyLogo" yaml:"companyLogo"`
	// The header image included in subscriber emails.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page#email_header_image StatusPage#email_header_image}
	EmailHeaderImage *string `field:"optional" json:"emailHeaderImage" yaml:"emailHeaderImage"`
	// Whether email notifications are enabled for the status page. Must be enabled when `subscriptions_enabled` is `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page#email_notifications_enabled StatusPage#email_notifications_enabled}
	EmailNotificationsEnabled interface{} `field:"optional" json:"emailNotificationsEnabled" yaml:"emailNotificationsEnabled"`
	// The favicon displayed for the status page.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page#favicon StatusPage#favicon}
	Favicon *string `field:"optional" json:"favicon" yaml:"favicon"`
	// Whether Microsoft Teams subscriber notifications are enabled for the status page.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page#ms_teams_subscriptions_enabled StatusPage#ms_teams_subscriptions_enabled}
	MsTeamsSubscriptionsEnabled interface{} `field:"optional" json:"msTeamsSubscriptionsEnabled" yaml:"msTeamsSubscriptionsEnabled"`
	// Whether the RSS feed is enabled for the status page.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page#rss_feed_enabled StatusPage#rss_feed_enabled}
	RssFeedEnabled interface{} `field:"optional" json:"rssFeedEnabled" yaml:"rssFeedEnabled"`
	// The icon used for the status page's Slack app integration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page#slack_app_icon StatusPage#slack_app_icon}
	SlackAppIcon *string `field:"optional" json:"slackAppIcon" yaml:"slackAppIcon"`
	// Whether Slack subscriber notifications are enabled for the status page.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page#slack_subscriptions_enabled StatusPage#slack_subscriptions_enabled}
	SlackSubscriptionsEnabled interface{} `field:"optional" json:"slackSubscriptionsEnabled" yaml:"slackSubscriptionsEnabled"`
	// Whether the email subscription option is shown on the status page.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page#subscriptions_enabled StatusPage#subscriptions_enabled}
	SubscriptionsEnabled interface{} `field:"optional" json:"subscriptionsEnabled" yaml:"subscriptionsEnabled"`
	// The layout of components on the status page.
	//
	// Defaults to `list`. `grid` requires `visualization_type` to be `component_name_only`; changing `visualization_type` to any other value resets the layout to `list`. Valid values are `list`, `grid`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/datadog/datadog/4.34.0/docs/resources/status_page#visualization_layout StatusPage#visualization_layout}
	VisualizationLayout *string `field:"optional" json:"visualizationLayout" yaml:"visualizationLayout"`
}

