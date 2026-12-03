package platformhubfeeds

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/constants"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
)

// PlatformHubAwsElasticContainerRegistryFeed represents a Platform Hub Amazon
// Web Services (AWS) Elastic Container Registry (ECR) feed.
//
// Authenticate with an access key and secret key, with OIDC, or with the
// credentials of the machine running the step (UseMachineCredentials).
type PlatformHubAwsElasticContainerRegistryFeed struct {
	AccessKey             string                                               `json:"AccessKey,omitempty"`
	OidcAuthentication    *feeds.AwsElasticContainerRegistryOidcAuthentication `json:"OidcAuthentication,omitempty"`
	Region                string                                               `json:"Region" validate:"required"`
	SecretKey             *core.SensitiveValue                                 `json:"SecretKey,omitempty"`
	UseMachineCredentials bool                                                 `json:"UseMachineCredentials"`

	platformHubFeed
}

// NewPlatformHubAwsElasticContainerRegistryFeed creates and initializes a Platform Hub AWS Elastic Container Registry feed.
func NewPlatformHubAwsElasticContainerRegistryFeed(name string, region string, useMachineCredentials bool) (*PlatformHubAwsElasticContainerRegistryFeed, error) {
	if internal.IsEmpty(name) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError(constants.ParameterName)
	}

	if internal.IsEmpty(region) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("region")
	}

	feed := PlatformHubAwsElasticContainerRegistryFeed{
		Region:                region,
		UseMachineCredentials: useMachineCredentials,
		platformHubFeed:       *newPlatformHubFeed(name, feeds.FeedTypeAwsElasticContainerRegistry),
	}

	if err := feed.Validate(); err != nil {
		return nil, err
	}

	return &feed, nil
}

// Validate checks the state of the feed and returns an error if invalid.
func (f *PlatformHubAwsElasticContainerRegistryFeed) Validate() error {
	return validate(f)
}
