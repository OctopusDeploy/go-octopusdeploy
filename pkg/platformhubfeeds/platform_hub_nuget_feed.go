package platformhubfeeds

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/constants"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
)

// PlatformHubNuGetFeed represents a Platform Hub NuGet feed.
type PlatformHubNuGetFeed struct {
	DownloadAttempts            int                  `json:"DownloadAttempts"`
	DownloadRetryBackoffSeconds int                  `json:"DownloadRetryBackoffSeconds"`
	EnhancedMode                bool                 `json:"EnhancedMode"`
	FeedURI                     string               `json:"FeedUri" validate:"required"`
	Password                    *core.SensitiveValue `json:"Password,omitempty"`
	Username                    string               `json:"Username,omitempty"`

	platformHubFeed
}

// NewPlatformHubNuGetFeed creates and initializes a Platform Hub NuGet feed.
func NewPlatformHubNuGetFeed(name string, feedURI string) (*PlatformHubNuGetFeed, error) {
	if internal.IsEmpty(name) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError(constants.ParameterName)
	}

	if internal.IsEmpty(feedURI) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("feedURI")
	}

	feed := PlatformHubNuGetFeed{
		DownloadAttempts:            defaultDownloadAttempts,
		DownloadRetryBackoffSeconds: defaultDownloadRetryBackoffSeconds,
		FeedURI:                     feedURI,
		platformHubFeed:             *newPlatformHubFeed(name, feeds.FeedTypeNuGet),
	}

	if err := feed.Validate(); err != nil {
		return nil, err
	}

	return &feed, nil
}

// Validate checks the state of the feed and returns an error if invalid.
func (f *PlatformHubNuGetFeed) Validate() error {
	return validate(f)
}
