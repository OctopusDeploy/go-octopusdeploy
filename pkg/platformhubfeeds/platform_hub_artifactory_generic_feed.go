package platformhubfeeds

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/constants"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
)

// PlatformHubArtifactoryGenericFeed represents a Platform Hub Artifactory Generic feed.
type PlatformHubArtifactoryGenericFeed struct {
	FeedURI     string               `json:"FeedUri" validate:"required"`
	LayoutRegex string               `json:"LayoutRegex,omitempty"`
	Password    *core.SensitiveValue `json:"Password,omitempty"`
	Repository  string               `json:"Repository" validate:"required"`
	Username    string               `json:"Username,omitempty"`

	platformHubFeed
}

// NewPlatformHubArtifactoryGenericFeed creates and initializes a Platform Hub Artifactory Generic feed.
func NewPlatformHubArtifactoryGenericFeed(name string, feedURI string, repository string) (*PlatformHubArtifactoryGenericFeed, error) {
	if internal.IsEmpty(name) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError(constants.ParameterName)
	}

	if internal.IsEmpty(feedURI) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("feedURI")
	}

	if internal.IsEmpty(repository) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("repository")
	}

	feed := PlatformHubArtifactoryGenericFeed{
		FeedURI:         feedURI,
		Repository:      repository,
		platformHubFeed: *newPlatformHubFeed(name, feeds.FeedTypeArtifactoryGeneric),
	}

	if err := feed.Validate(); err != nil {
		return nil, err
	}

	return &feed, nil
}

// Validate checks the state of the feed and returns an error if invalid.
func (f *PlatformHubArtifactoryGenericFeed) Validate() error {
	return validate(f)
}
