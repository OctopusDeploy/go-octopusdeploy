package platformhubfeeds

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/constants"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
)

// PlatformHubGitHubFeed represents a Platform Hub GitHub repository feed.
type PlatformHubGitHubFeed struct {
	DownloadAttempts            int                  `json:"DownloadAttempts"`
	DownloadRetryBackoffSeconds int                  `json:"DownloadRetryBackoffSeconds"`
	FeedURI                     string               `json:"FeedUri" validate:"required"`
	Password                    *core.SensitiveValue `json:"Password,omitempty"`
	Username                    string               `json:"Username,omitempty"`

	platformHubFeed
}

// NewPlatformHubGitHubFeed creates and initializes a Platform Hub GitHub repository feed.
func NewPlatformHubGitHubFeed(name string, feedURI string) (*PlatformHubGitHubFeed, error) {
	if internal.IsEmpty(name) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError(constants.ParameterName)
	}

	if internal.IsEmpty(feedURI) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("feedURI")
	}

	feed := PlatformHubGitHubFeed{
		DownloadAttempts:            defaultDownloadAttempts,
		DownloadRetryBackoffSeconds: defaultDownloadRetryBackoffSeconds,
		FeedURI:                     feedURI,
		platformHubFeed:             *newPlatformHubFeed(name, feeds.FeedTypeGitHub),
	}

	if err := feed.Validate(); err != nil {
		return nil, err
	}

	return &feed, nil
}

// Validate checks the state of the feed and returns an error if invalid.
func (f *PlatformHubGitHubFeed) Validate() error {
	return validate(f)
}
