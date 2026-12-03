package platformhubfeeds

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/constants"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
)

// PlatformHubGcsStorageFeed represents a Platform Hub Google Cloud Storage
// feed. Authenticate with a service account key (UseServiceAccountKey) or with
// OIDC.
type PlatformHubGcsStorageFeed struct {
	DownloadAttempts            int                                              `json:"DownloadAttempts"`
	DownloadRetryBackoffSeconds int                                              `json:"DownloadRetryBackoffSeconds"`
	OidcAuthentication          *feeds.GoogleContainerRegistryOidcAuthentication `json:"OidcAuthentication,omitempty"`
	Project                     string                                           `json:"Project,omitempty"`
	ServiceAccountJsonKey       *core.SensitiveValue                             `json:"ServiceAccountJsonKey,omitempty"`
	UseServiceAccountKey        bool                                             `json:"UseServiceAccountKey"`

	platformHubFeed
}

// NewPlatformHubGcsStorageFeed creates and initializes a Platform Hub Google Cloud Storage feed.
func NewPlatformHubGcsStorageFeed(name string, useServiceAccountKey bool) (*PlatformHubGcsStorageFeed, error) {
	if internal.IsEmpty(name) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError(constants.ParameterName)
	}

	feed := PlatformHubGcsStorageFeed{
		DownloadAttempts:            defaultDownloadAttempts,
		DownloadRetryBackoffSeconds: defaultDownloadRetryBackoffSeconds,
		UseServiceAccountKey:        useServiceAccountKey,
		platformHubFeed:             *newPlatformHubFeed(name, feeds.FeedTypeGcsStorage),
	}

	if err := feed.Validate(); err != nil {
		return nil, err
	}

	return &feed, nil
}

// Validate checks the state of the feed and returns an error if invalid.
func (f *PlatformHubGcsStorageFeed) Validate() error {
	return validate(f)
}
