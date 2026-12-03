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

func TestPlatformHubAzureContainerRegistryFeedNew(t *testing.T) {
	name := internal.GetRandomName()
	feedURI := "https://example.azurecr.io"

	_, err := NewPlatformHubAzureContainerRegistryFeed("", feedURI)
	require.Error(t, err)

	_, err = NewPlatformHubAzureContainerRegistryFeed(name, "")
	require.Error(t, err)

	feed, err := NewPlatformHubAzureContainerRegistryFeed(name, feedURI)
	require.NoError(t, err)
	require.NoError(t, feed.Validate())
	require.Equal(t, feeds.FeedTypeAzureContainerRegistry, feed.GetFeedType())
	require.Equal(t, name, feed.GetName())
	require.Equal(t, feedURI, feed.FeedURI)
	require.Equal(t, 5, feed.DownloadAttempts)
	require.Equal(t, 10, feed.DownloadRetryBackoffSeconds)
	require.Nil(t, feed.OidcAuthentication)
}

func TestPlatformHubAzureContainerRegistryFeedMarshalJSON(t *testing.T) {
	name := internal.GetRandomName()

	feed, err := NewPlatformHubAzureContainerRegistryFeed(name, "https://example.azurecr.io")
	require.NoError(t, err)
	feed.OidcAuthentication = &feeds.AzureContainerRegistryOidcAuthentication{
		Audience:    "api://AzureADTokenExchange",
		ClientId:    "client-id",
		SubjectKeys: []string{"space"},
		TenantId:    "tenant-id",
	}

	expectedJSON := fmt.Sprintf(`{
		"FeedType": "AzureContainerRegistry",
		"Name": "%s",
		"FeedUri": "https://example.azurecr.io",
		"DownloadAttempts": 5,
		"DownloadRetryBackoffSeconds": 10,
		"OidcAuthentication": {
			"Audience": "api://AzureADTokenExchange",
			"ClientId": "client-id",
			"SubjectKeys": ["space"],
			"TenantId": "tenant-id"
		}
	}`, name)

	feedAsJSON, err := json.Marshal(feed)
	require.NoError(t, err)
	jsonassert.New(t).Assertf(expectedJSON, "%s", string(feedAsJSON))
}
