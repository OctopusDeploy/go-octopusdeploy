package platformhubfeeds

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
)

// PlatformHubAzureContainerRegistryFeed represents a Platform Hub Azure
// Container Registry feed. Authenticate with a username and password or with
// OIDC.
type PlatformHubAzureContainerRegistryFeed struct {
	OidcAuthentication *feeds.AzureContainerRegistryOidcAuthentication `json:"OidcAuthentication,omitempty"`

	PlatformHubDockerFeed
}

// NewPlatformHubAzureContainerRegistryFeed creates and initializes a Platform Hub Azure Container Registry feed.
func NewPlatformHubAzureContainerRegistryFeed(name string, feedURI string) (*PlatformHubAzureContainerRegistryFeed, error) {
	dockerFeed, err := newPlatformHubDockerFeed(name, feedURI, feeds.FeedTypeAzureContainerRegistry)
	if err != nil {
		return nil, err
	}

	feed := PlatformHubAzureContainerRegistryFeed{
		PlatformHubDockerFeed: *dockerFeed,
	}

	if err := feed.Validate(); err != nil {
		return nil, err
	}

	return &feed, nil
}

// Validate checks the state of the feed and returns an error if invalid.
func (f *PlatformHubAzureContainerRegistryFeed) Validate() error {
	return validate(f)
}
