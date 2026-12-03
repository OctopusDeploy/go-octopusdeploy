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

func TestPlatformHubAwsElasticContainerRegistryFeedNew(t *testing.T) {
	name := internal.GetRandomName()
	region := "us-east-1"

	testCases := []struct {
		TestName string
		IsError  bool
		Name     string
		Region   string
	}{
		{"Valid", false, name, region},
		{"EmptyName", true, "", region},
		{"WhitespaceName", true, " ", region},
		{"EmptyRegion", true, name, ""},
	}
	for _, tc := range testCases {
		t.Run(tc.TestName, func(t *testing.T) {
			feed, err := NewPlatformHubAwsElasticContainerRegistryFeed(tc.Name, tc.Region, false)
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

	feed, err := NewPlatformHubAwsElasticContainerRegistryFeed(name, region, true)
	require.NoError(t, err)
	require.Equal(t, feeds.FeedTypeAwsElasticContainerRegistry, feed.GetFeedType())
	require.Equal(t, name, feed.GetName())
	require.Equal(t, region, feed.Region)
	require.True(t, feed.UseMachineCredentials)
	require.Nil(t, feed.OidcAuthentication)
}

func TestPlatformHubAwsElasticContainerRegistryFeedMarshalJSON(t *testing.T) {
	name := internal.GetRandomName()
	secretKey := core.NewSensitiveValue(internal.GetRandomName())

	secretKeyAsJSON, err := json.Marshal(secretKey)
	require.NoError(t, err)

	feed, err := NewPlatformHubAwsElasticContainerRegistryFeed(name, "us-east-1", false)
	require.NoError(t, err)
	feed.AccessKey = "access-key"
	feed.SecretKey = secretKey

	expectedJSON := fmt.Sprintf(`{
		"FeedType": "AwsElasticContainerRegistry",
		"Name": "%s",
		"Region": "us-east-1",
		"AccessKey": "access-key",
		"SecretKey": %s,
		"UseMachineCredentials": false
	}`, name, secretKeyAsJSON)

	feedAsJSON, err := json.Marshal(feed)
	require.NoError(t, err)
	jsonassert.New(t).Assertf(expectedJSON, "%s", string(feedAsJSON))
}

func TestPlatformHubAwsElasticContainerRegistryFeedMarshalJSONWithOidc(t *testing.T) {
	name := internal.GetRandomName()

	feed, err := NewPlatformHubAwsElasticContainerRegistryFeed(name, "us-east-1", false)
	require.NoError(t, err)
	feed.OidcAuthentication = &feeds.AwsElasticContainerRegistryOidcAuthentication{
		Audience:        "sts.amazonaws.com",
		RoleArn:         "arn:aws:iam::123456789012:role/ecr",
		SessionDuration: "3600",
		SubjectKeys:     []string{"space", "feed"},
	}

	expectedJSON := fmt.Sprintf(`{
		"FeedType": "AwsElasticContainerRegistry",
		"Name": "%s",
		"Region": "us-east-1",
		"UseMachineCredentials": false,
		"OidcAuthentication": {
			"Audience": "sts.amazonaws.com",
			"RoleArn": "arn:aws:iam::123456789012:role/ecr",
			"SessionDuration": "3600",
			"SubjectKeys": ["space", "feed"]
		}
	}`, name)

	feedAsJSON, err := json.Marshal(feed)
	require.NoError(t, err)
	jsonassert.New(t).Assertf(expectedJSON, "%s", string(feedAsJSON))
}
