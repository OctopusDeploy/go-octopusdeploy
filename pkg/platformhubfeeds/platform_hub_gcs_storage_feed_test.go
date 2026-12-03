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

func TestPlatformHubGcsStorageFeedNew(t *testing.T) {
	name := internal.GetRandomName()

	_, err := NewPlatformHubGcsStorageFeed("", true)
	require.Error(t, err)

	_, err = NewPlatformHubGcsStorageFeed(" ", true)
	require.Error(t, err)

	feed, err := NewPlatformHubGcsStorageFeed(name, true)
	require.NoError(t, err)
	require.NoError(t, feed.Validate())
	require.Equal(t, feeds.FeedTypeGcsStorage, feed.GetFeedType())
	require.Equal(t, name, feed.GetName())
	require.True(t, feed.UseServiceAccountKey)
	require.Equal(t, 5, feed.DownloadAttempts)
	require.Equal(t, 10, feed.DownloadRetryBackoffSeconds)
}

func TestPlatformHubGcsStorageFeedMarshalJSON(t *testing.T) {
	name := internal.GetRandomName()
	jsonKey := core.NewSensitiveValue(`{"type":"service_account"}`)

	jsonKeyAsJSON, err := json.Marshal(jsonKey)
	require.NoError(t, err)

	feed, err := NewPlatformHubGcsStorageFeed(name, true)
	require.NoError(t, err)
	feed.ServiceAccountJsonKey = jsonKey
	feed.Project = "my-project"

	expectedJSON := fmt.Sprintf(`{
		"FeedType": "GcsStorage",
		"Name": "%s",
		"UseServiceAccountKey": true,
		"ServiceAccountJsonKey": %s,
		"Project": "my-project",
		"DownloadAttempts": 5,
		"DownloadRetryBackoffSeconds": 10
	}`, name, jsonKeyAsJSON)

	feedAsJSON, err := json.Marshal(feed)
	require.NoError(t, err)
	jsonassert.New(t).Assertf(expectedJSON, "%s", string(feedAsJSON))
}

func TestPlatformHubGcsStorageFeedMarshalJSONWithOidc(t *testing.T) {
	name := internal.GetRandomName()

	feed, err := NewPlatformHubGcsStorageFeed(name, false)
	require.NoError(t, err)
	feed.OidcAuthentication = &feeds.GoogleContainerRegistryOidcAuthentication{
		Audience:    "audience",
		SubjectKeys: []string{"space"},
	}

	expectedJSON := fmt.Sprintf(`{
		"FeedType": "GcsStorage",
		"Name": "%s",
		"UseServiceAccountKey": false,
		"OidcAuthentication": {
			"Audience": "audience",
			"SubjectKeys": ["space"]
		},
		"DownloadAttempts": 5,
		"DownloadRetryBackoffSeconds": 10
	}`, name)

	feedAsJSON, err := json.Marshal(feed)
	require.NoError(t, err)
	jsonassert.New(t).Assertf(expectedJSON, "%s", string(feedAsJSON))
}
