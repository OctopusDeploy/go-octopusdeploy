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

func TestPlatformHubArtifactoryGenericFeedNew(t *testing.T) {
	name := internal.GetRandomName()
	feedURI := "https://example.jfrog.io"
	repository := "generic-local"

	testCases := []struct {
		TestName   string
		IsError    bool
		Name       string
		FeedURI    string
		Repository string
	}{
		{"Valid", false, name, feedURI, repository},
		{"EmptyName", true, "", feedURI, repository},
		{"WhitespaceName", true, " ", feedURI, repository},
		{"EmptyFeedURI", true, name, "", repository},
		{"EmptyRepository", true, name, feedURI, ""},
	}
	for _, tc := range testCases {
		t.Run(tc.TestName, func(t *testing.T) {
			feed, err := NewPlatformHubArtifactoryGenericFeed(tc.Name, tc.FeedURI, tc.Repository)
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

	feed, err := NewPlatformHubArtifactoryGenericFeed(name, feedURI, repository)
	require.NoError(t, err)
	require.Equal(t, feeds.FeedTypeArtifactoryGeneric, feed.GetFeedType())
	require.Equal(t, name, feed.GetName())
	require.Equal(t, feedURI, feed.FeedURI)
	require.Equal(t, repository, feed.Repository)
	require.Empty(t, feed.GetID())
}

func TestPlatformHubArtifactoryGenericFeedMarshalJSON(t *testing.T) {
	name := internal.GetRandomName()
	password := core.NewSensitiveValue(internal.GetRandomName())

	passwordAsJSON, err := json.Marshal(password)
	require.NoError(t, err)

	feed, err := NewPlatformHubArtifactoryGenericFeed(name, "https://example.jfrog.io", "generic-local")
	require.NoError(t, err)
	feed.Username = "user"
	feed.Password = password
	feed.LayoutRegex = "(?<orgPath>.+?)/(?<module>[^/]+)"

	expectedJSON := fmt.Sprintf(`{
		"FeedType": "ArtifactoryGeneric",
		"Name": "%s",
		"FeedUri": "https://example.jfrog.io",
		"Repository": "generic-local",
		"LayoutRegex": "(?<orgPath>.+?)/(?<module>[^/]+)",
		"Username": "user",
		"Password": %s
	}`, name, passwordAsJSON)

	feedAsJSON, err := json.Marshal(feed)
	require.NoError(t, err)
	jsonassert.New(t).Assertf(expectedJSON, "%s", string(feedAsJSON))
}
