package platformhubfeeds

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/constants"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
)

// PlatformHubDockerFeed represents a Platform Hub Docker container registry feed.
type PlatformHubDockerFeed struct {
	APIVersion                  string               `json:"ApiVersion,omitempty"`
	DownloadAttempts            int                  `json:"DownloadAttempts"`
	DownloadRetryBackoffSeconds int                  `json:"DownloadRetryBackoffSeconds"`
	FeedURI                     string               `json:"FeedUri" validate:"required"`
	Password                    *core.SensitiveValue `json:"Password,omitempty"`
	RegistryPath                string               `json:"RegistryPath,omitempty"`
	Username                    string               `json:"Username,omitempty"`

	platformHubFeed
}

// NewPlatformHubDockerFeed creates and initializes a Platform Hub Docker container registry feed.
func NewPlatformHubDockerFeed(name string, feedURI string) (*PlatformHubDockerFeed, error) {
	return newPlatformHubDockerFeed(name, feedURI, feeds.FeedTypeDocker)
}

func newPlatformHubDockerFeed(name string, feedURI string, feedType feeds.FeedType) (*PlatformHubDockerFeed, error) {
	if internal.IsEmpty(name) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError(constants.ParameterName)
	}

	if internal.IsEmpty(feedURI) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("feedURI")
	}

	feed := PlatformHubDockerFeed{
		DownloadAttempts:            defaultDownloadAttempts,
		DownloadRetryBackoffSeconds: defaultDownloadRetryBackoffSeconds,
		FeedURI:                     feedURI,
		platformHubFeed:             *newPlatformHubFeed(name, feedType),
	}

	if err := feed.Validate(); err != nil {
		return nil, err
	}

	return &feed, nil
}

// Validate checks the state of the feed and returns an error if invalid.
func (f *PlatformHubDockerFeed) Validate() error {
	return validate(f)
}
