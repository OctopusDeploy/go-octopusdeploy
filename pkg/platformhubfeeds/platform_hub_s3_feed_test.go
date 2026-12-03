package platformhubfeeds

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/kinbiko/jsonassert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
)

func TestPlatformHubS3FeedNew(t *testing.T) {
	name := internal.GetRandomName()

	_, err := NewPlatformHubS3Feed("", true)
	require.Error(t, err)

	_, err = NewPlatformHubS3Feed(" ", true)
	require.Error(t, err)

	feed, err := NewPlatformHubS3Feed(name, true)
	require.NoError(t, err)
	require.NoError(t, feed.Validate())
	require.Equal(t, feeds.FeedTypeS3, feed.GetFeedType())
	require.Equal(t, name, feed.GetName())
	require.True(t, feed.UseMachineCredentials)
}

func TestPlatformHubS3FeedMarshalJSON(t *testing.T) {
	name := internal.GetRandomName()
	secretKey := core.NewSensitiveValue(internal.GetRandomName())

	secretKeyAsJSON, err := json.Marshal(secretKey)
	require.NoError(t, err)

	feed, err := NewPlatformHubS3Feed(name, false)
	require.NoError(t, err)
	feed.AccessKey = "access-key"
	feed.SecretKey = secretKey
	feed.Region = "us-west-2"
	feed.Endpoint = "https://s3.example.com"

	expectedJSON := fmt.Sprintf(`{
		"FeedType": "S3",
		"Name": "%s",
		"UseMachineCredentials": false,
		"AccessKey": "access-key",
		"SecretKey": %s,
		"Region": "us-west-2",
		"Endpoint": "https://s3.example.com"
	}`, name, secretKeyAsJSON)

	feedAsJSON, err := json.Marshal(feed)
	require.NoError(t, err)
	jsonassert.New(t).Assertf(expectedJSON, "%s", string(feedAsJSON))
}
