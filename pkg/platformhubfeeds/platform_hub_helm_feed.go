package platformhubfeeds

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/constants"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
)

// PlatformHubHelmFeed represents a Platform Hub Helm feed.
type PlatformHubHelmFeed struct {
	FeedURI  string               `json:"FeedUri" validate:"required"`
	Password *core.SensitiveValue `json:"Password,omitempty"`
	Username string               `json:"Username,omitempty"`

	platformHubFeed
}

// NewPlatformHubHelmFeed creates and initializes a Platform Hub Helm feed.
func NewPlatformHubHelmFeed(name string, feedURI string) (*PlatformHubHelmFeed, error) {
	if internal.IsEmpty(name) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError(constants.ParameterName)
	}

	if internal.IsEmpty(feedURI) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("feedURI")
	}

	feed := PlatformHubHelmFeed{
		FeedURI:         feedURI,
		platformHubFeed: *newPlatformHubFeed(name, feeds.FeedTypeHelm),
	}

	if err := feed.Validate(); err != nil {
		return nil, err
	}

	return &feed, nil
}

// Validate checks the state of the feed and returns an error if invalid.
func (f *PlatformHubHelmFeed) Validate() error {
	return validate(f)
}
