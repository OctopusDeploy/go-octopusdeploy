package platformhubfeeds

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/constants"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
)

// PlatformHubMavenFeed represents a Platform Hub Maven feed.
type PlatformHubMavenFeed struct {
	DownloadAttempts            int                  `json:"DownloadAttempts"`
	DownloadRetryBackoffSeconds int                  `json:"DownloadRetryBackoffSeconds"`
	FeedURI                     string               `json:"FeedUri" validate:"required"`
	Password                    *core.SensitiveValue `json:"Password,omitempty"`
	Username                    string               `json:"Username,omitempty"`

	platformHubFeed
}

// NewPlatformHubMavenFeed creates and initializes a Platform Hub Maven feed.
func NewPlatformHubMavenFeed(name string, feedURI string) (*PlatformHubMavenFeed, error) {
	if internal.IsEmpty(name) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError(constants.ParameterName)
	}

	if internal.IsEmpty(feedURI) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("feedURI")
	}

	feed := PlatformHubMavenFeed{
		DownloadAttempts:            defaultDownloadAttempts,
		DownloadRetryBackoffSeconds: defaultDownloadRetryBackoffSeconds,
		FeedURI:                     feedURI,
		platformHubFeed:             *newPlatformHubFeed(name, feeds.FeedTypeMaven),
	}

	if err := feed.Validate(); err != nil {
		return nil, err
	}

	return &feed, nil
}

// Validate checks the state of the feed and returns an error if invalid.
func (f *PlatformHubMavenFeed) Validate() error {
	return validate(f)
}
