package platformhubfeeds

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/constants"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
)

// PlatformHubS3Feed represents a Platform Hub Amazon Web Services (AWS) S3
// bucket feed. The server requires AccessKey and SecretKey unless
// UseMachineCredentials is set.
type PlatformHubS3Feed struct {
	AccessKey             string               `json:"AccessKey,omitempty"`
	Endpoint              string               `json:"Endpoint,omitempty"`
	Region                string               `json:"Region,omitempty"`
	SecretKey             *core.SensitiveValue `json:"SecretKey,omitempty"`
	UseMachineCredentials bool                 `json:"UseMachineCredentials"`

	platformHubFeed
}

// NewPlatformHubS3Feed creates and initializes a Platform Hub S3 bucket feed.
func NewPlatformHubS3Feed(name string, useMachineCredentials bool) (*PlatformHubS3Feed, error) {
	if internal.IsEmpty(name) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError(constants.ParameterName)
	}

	feed := PlatformHubS3Feed{
		UseMachineCredentials: useMachineCredentials,
		platformHubFeed:       *newPlatformHubFeed(name, feeds.FeedTypeS3),
	}

	if err := feed.Validate(); err != nil {
		return nil, err
	}

	return &feed, nil
}

// Validate checks the state of the feed and returns an error if invalid.
func (f *PlatformHubS3Feed) Validate() error {
	return validate(f)
}
