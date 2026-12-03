package platformhubfeeds

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/kinbiko/jsonassert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
)

func TestPlatformHubGoogleContainerRegistryFeedNew(t *testing.T) {
	name := internal.GetRandomName()
	feedURI := "https://gcr.io"

	_, err := NewPlatformHubGoogleContainerRegistryFeed("", feedURI)
	require.Error(t, err)

	_, err = NewPlatformHubGoogleContainerRegistryFeed(name, "")
	require.Error(t, err)

	feed, err := NewPlatformHubGoogleContainerRegistryFeed(name, feedURI)
	require.NoError(t, err)
	require.NoError(t, feed.Validate())
	require.Equal(t, feeds.FeedTypeGoogleContainerRegistry, feed.GetFeedType())
	require.Equal(t, name, feed.GetName())
	require.Equal(t, feedURI, feed.FeedURI)
	require.Equal(t, 5, feed.DownloadAttempts)
	require.Equal(t, 10, feed.DownloadRetryBackoffSeconds)
	require.Nil(t, feed.OidcAuthentication)
}

func TestPlatformHubGoogleContainerRegistryFeedMarshalJSON(t *testing.T) {
	name := internal.GetRandomName()

	feed, err := NewPlatformHubGoogleContainerRegistryFeed(name, "https://gcr.io")
	require.NoError(t, err)
	feed.OidcAuthentication = &feeds.GoogleContainerRegistryOidcAuthentication{
		Audience:    "audience",
		SubjectKeys: []string{"space", "feed"},
	}

	expectedJSON := fmt.Sprintf(`{
		"FeedType": "GoogleContainerRegistry",
		"Name": "%s",
		"FeedUri": "https://gcr.io",
		"DownloadAttempts": 5,
		"DownloadRetryBackoffSeconds": 10,
		"OidcAuthentication": {
			"Audience": "audience",
			"SubjectKeys": ["space", "feed"]
		}
	}`, name)

	feedAsJSON, err := json.Marshal(feed)
	require.NoError(t, err)
	jsonassert.New(t).Assertf(expectedJSON, "%s", string(feedAsJSON))
}
