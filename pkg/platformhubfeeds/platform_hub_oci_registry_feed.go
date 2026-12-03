package platformhubfeeds

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/constants"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
)

// PlatformHubOciRegistryFeed represents a Platform Hub OCI registry feed.
type PlatformHubOciRegistryFeed struct {
	FeedURI  string               `json:"FeedUri" validate:"required"`
	Password *core.SensitiveValue `json:"Password,omitempty"`
	Username string               `json:"Username,omitempty"`

	platformHubFeed
}

// NewPlatformHubOciRegistryFeed creates and initializes a Platform Hub OCI registry feed.
func NewPlatformHubOciRegistryFeed(name string, feedURI string) (*PlatformHubOciRegistryFeed, error) {
	if internal.IsEmpty(name) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError(constants.ParameterName)
	}

	if internal.IsEmpty(feedURI) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("feedURI")
	}

	feed := PlatformHubOciRegistryFeed{
		FeedURI:         feedURI,
		platformHubFeed: *newPlatformHubFeed(name, feeds.FeedTypeOCIRegistry),
	}

	if err := feed.Validate(); err != nil {
		return nil, err
	}

	return &feed, nil
}

// Validate checks the state of the feed and returns an error if invalid.
func (f *PlatformHubOciRegistryFeed) Validate() error {
	return validate(f)
}
