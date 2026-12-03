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

func TestPlatformHubDockerFeedNew(t *testing.T) {
	name := internal.GetRandomName()
	feedURI := "https://index.docker.io"

	testCases := []struct {
		TestName string
		IsError  bool
		Name     string
		FeedURI  string
	}{
		{"Valid", false, name, feedURI},
		{"EmptyName", true, "", feedURI},
		{"WhitespaceName", true, " ", feedURI},
		{"EmptyFeedURI", true, name, ""},
	}
	for _, tc := range testCases {
		t.Run(tc.TestName, func(t *testing.T) {
			feed, err := NewPlatformHubDockerFeed(tc.Name, tc.FeedURI)
			if tc.IsError {
				require.Error(t, err)
				require.Nil(t, feed)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, feed)
			require.NoError(t, feed.Validate())
		})
	}

	feed, err := NewPlatformHubDockerFeed(name, feedURI)
	require.NoError(t, err)
	require.Equal(t, feeds.FeedTypeDocker, feed.GetFeedType())
	require.Equal(t, name, feed.GetName())
	require.Equal(t, feedURI, feed.FeedURI)
	require.Equal(t, 5, feed.DownloadAttempts)
	require.Equal(t, 10, feed.DownloadRetryBackoffSeconds)
}

func TestPlatformHubDockerFeedMarshalJSON(t *testing.T) {
	name := internal.GetRandomName()
	password := core.NewSensitiveValue(internal.GetRandomName())

	passwordAsJSON, err := json.Marshal(password)
	require.NoError(t, err)

	feed, err := NewPlatformHubDockerFeed(name, "https://index.docker.io")
	require.NoError(t, err)
	feed.APIVersion = "v2"
	feed.RegistryPath = "library"
	feed.Username = "user"
	feed.Password = password
	feed.DownloadRetryBackoffSeconds = 0

	expectedJSON := fmt.Sprintf(`{
		"FeedType": "Docker",
		"Name": "%s",
		"FeedUri": "https://index.docker.io",
		"ApiVersion": "v2",
		"RegistryPath": "library",
		"DownloadAttempts": 5,
		"DownloadRetryBackoffSeconds": 0,
		"Username": "user",
		"Password": %s
	}`, name, passwordAsJSON)

	feedAsJSON, err := json.Marshal(feed)
	require.NoError(t, err)
	jsonassert.New(t).Assertf(expectedJSON, "%s", string(feedAsJSON))
}
