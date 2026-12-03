package platformhubfeeds

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
)

// PlatformHubGoogleContainerRegistryFeed represents a Platform Hub Google
// Container Registry feed. Authenticate with a username and password or with
// OIDC.
type PlatformHubGoogleContainerRegistryFeed struct {
	OidcAuthentication *feeds.GoogleContainerRegistryOidcAuthentication `json:"OidcAuthentication,omitempty"`

	PlatformHubDockerFeed
}

// NewPlatformHubGoogleContainerRegistryFeed creates and initializes a Platform Hub Google Container Registry feed.
func NewPlatformHubGoogleContainerRegistryFeed(name string, feedURI string) (*PlatformHubGoogleContainerRegistryFeed, error) {
	dockerFeed, err := newPlatformHubDockerFeed(name, feedURI, feeds.FeedTypeGoogleContainerRegistry)
	if err != nil {
		return nil, err
	}

	feed := PlatformHubGoogleContainerRegistryFeed{
		PlatformHubDockerFeed: *dockerFeed,
	}

	if err := feed.Validate(); err != nil {
		return nil, err
	}

	return &feed, nil
}

// Validate checks the state of the feed and returns an error if invalid.
func (f *PlatformHubGoogleContainerRegistryFeed) Validate() error {
	return validate(f)
}
