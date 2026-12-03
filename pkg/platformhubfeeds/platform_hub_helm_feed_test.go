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

func TestPlatformHubHelmFeedNew(t *testing.T) {
	name := internal.GetRandomName()
	feedURI := "https://charts.example.com"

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
			feed, err := NewPlatformHubHelmFeed(tc.Name, tc.FeedURI)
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

	feed, err := NewPlatformHubHelmFeed(name, feedURI)
	require.NoError(t, err)
	require.Equal(t, feeds.FeedTypeHelm, feed.GetFeedType())
	require.Equal(t, name, feed.GetName())
	require.Equal(t, feedURI, feed.FeedURI)
	require.Empty(t, feed.GetID())
	require.Empty(t, feed.GetSlug())
	require.NotNil(t, feed.GetLinks())
}

func TestPlatformHubHelmFeedMarshalJSON(t *testing.T) {
	name := internal.GetRandomName()
	feedURI := "https://charts.example.com"
	username := internal.GetRandomName()
	password := core.NewSensitiveValue(internal.GetRandomName())

	passwordAsJSON, err := json.Marshal(password)
	require.NoError(t, err)

	feed, err := NewPlatformHubHelmFeed(name, feedURI)
	require.NoError(t, err)
	feed.Username = username
	feed.Password = password
	feed.Slug = "my-slug"

	expectedJSON := fmt.Sprintf(`{
		"FeedType": "Helm",
		"Name": "%s",
		"Slug": "my-slug",
		"FeedUri": "%s",
		"Username": "%s",
		"Password": %s
	}`, name, feedURI, username, passwordAsJSON)

	feedAsJSON, err := json.Marshal(feed)
	require.NoError(t, err)
	jsonassert.New(t).Assertf(expectedJSON, "%s", string(feedAsJSON))
}
