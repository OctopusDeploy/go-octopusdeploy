package feeds

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
)

// toFeedFromJSON unmarshals a server payload into a FeedResource and converts
// it the same way the feed service does when reading.
func toFeedFromJSON(t *testing.T, payload string) IFeed {
	t.Helper()
	var feedResource FeedResource
	require.NoError(t, json.Unmarshal([]byte(payload), &feedResource))
	feed, err := ToFeed(&feedResource)
	require.NoError(t, err)
	require.NotNil(t, feed)
	return feed
}

func TestToFeedS3WithoutKeys(t *testing.T) {
	feed := toFeedFromJSON(t, `{
		"Id": "Feeds-1",
		"Name": "s3 without keys",
		"FeedType": "S3",
		"SpaceId": "Spaces-1",
		"UseMachineCredentials": false,
		"AccessKey": null,
		"SecretKey": null
	}`)

	s3Feed, ok := feed.(*S3Feed)
	require.True(t, ok)
	assert.Equal(t, "Feeds-1", s3Feed.GetID())
	assert.Equal(t, "s3 without keys", s3Feed.GetName())
	assert.Equal(t, "Spaces-1", s3Feed.GetSpaceID())
	assert.False(t, s3Feed.UseMachineCredentials)
	assert.Empty(t, s3Feed.AccessKey)
	assert.Nil(t, s3Feed.SecretKey)
}

func TestToFeedEcrWithMachineCredentials(t *testing.T) {
	feed := toFeedFromJSON(t, `{
		"Id": "Feeds-2",
		"Name": "ecr machine credentials",
		"FeedType": "AwsElasticContainerRegistry",
		"Region": "us-east-1",
		"AccessKey": null,
		"SecretKey": null,
		"OidcAuthentication": null,
		"UseMachineCredentials": true
	}`)

	ecr, ok := feed.(*AwsElasticContainerRegistry)
	require.True(t, ok)
	assert.Equal(t, "Feeds-2", ecr.GetID())
	assert.Equal(t, "us-east-1", ecr.Region)
	assert.True(t, ecr.UseMachineCredentials)
	assert.Empty(t, ecr.AccessKey)
	assert.Nil(t, ecr.SecretKey)
	assert.Nil(t, ecr.OidcAuthentication)

	feedResource, err := ToFeedResource(ecr)
	require.NoError(t, err)
	assert.True(t, feedResource.UseMachineCredentials)
}

func TestToFeedEcrWithoutKeysOrRole(t *testing.T) {
	feed := toFeedFromJSON(t, `{
		"Name": "ecr without keys",
		"FeedType": "AwsElasticContainerRegistry",
		"Region": "",
		"AccessKey": "AKIAEXAMPLE",
		"SecretKey": null
	}`)

	ecr, ok := feed.(*AwsElasticContainerRegistry)
	require.True(t, ok)
	assert.Equal(t, "AKIAEXAMPLE", ecr.AccessKey)
	assert.Nil(t, ecr.SecretKey)
	assert.Empty(t, ecr.Region)
}

func TestToFeedAzureContainerRegistryWithUsernameOnly(t *testing.T) {
	feed := toFeedFromJSON(t, `{
		"Name": "acr username only",
		"FeedType": "AzureContainerRegistry",
		"FeedUri": "https://example.azurecr.io",
		"RegistryPath": "path",
		"ApiVersion": "v2",
		"DownloadAttempts": 3,
		"DownloadRetryBackoffSeconds": 7,
		"Username": "bob",
		"Password": {"HasValue": false, "NewValue": null, "Hint": null},
		"OidcAuthentication": null
	}`)

	acr, ok := feed.(*AzureContainerRegistry)
	require.True(t, ok)
	assert.Equal(t, FeedTypeAzureContainerRegistry, acr.GetFeedType())
	assert.Equal(t, "bob", acr.GetUsername())
	assert.False(t, acr.GetPassword().HasValue)
	assert.Equal(t, "https://example.azurecr.io", acr.FeedURI)
	assert.Equal(t, "path", acr.RegistryPath)
	assert.Equal(t, "v2", acr.APIVersion)
	assert.Equal(t, 3, acr.DownloadAttempts)
	assert.Equal(t, 7, acr.DownloadRetryBackoffSeconds)
	assert.Nil(t, acr.OidcAuthentication)
}

func TestToFeedContainerRegistriesWithoutPassword(t *testing.T) {
	for _, feedType := range []FeedType{FeedTypeAzureContainerRegistry, FeedTypeGoogleContainerRegistry} {
		t.Run(string(feedType), func(t *testing.T) {
			feed := toFeedFromJSON(t, `{"Name": "no password", "FeedType": "`+string(feedType)+`", "Username": "bob"}`)
			assert.Equal(t, feedType, feed.GetFeedType())
			assert.Equal(t, "bob", feed.GetUsername())
			assert.Nil(t, feed.GetPassword())
		})
	}
}

func TestToFeedGcsStorageWithoutCredentials(t *testing.T) {
	feed := toFeedFromJSON(t, `{
		"Name": "gcs without credentials",
		"FeedType": "GcsStorage",
		"UseServiceAccountKey": false,
		"ServiceAccountJsonKey": null,
		"Project": null,
		"OidcAuthentication": null,
		"DownloadAttempts": 5,
		"DownloadRetryBackoffSeconds": 10
	}`)

	gcs, ok := feed.(*GcsStorageFeed)
	require.True(t, ok)
	assert.False(t, gcs.UseServiceAccountKey)
	assert.Nil(t, gcs.ServiceAccountJsonKey)
	assert.Nil(t, gcs.OidcAuthentication)
	assert.Equal(t, 5, gcs.DownloadAttempts)
	assert.Equal(t, 10, gcs.DownloadRetryBackoffSeconds)
}

func TestToFeedGcsStorageWithServiceAccountKey(t *testing.T) {
	feed := toFeedFromJSON(t, `{
		"Name": "gcs with key",
		"FeedType": "GcsStorage",
		"UseServiceAccountKey": true,
		"ServiceAccountJsonKey": {"HasValue": true},
		"Project": "my-project"
	}`)

	gcs, ok := feed.(*GcsStorageFeed)
	require.True(t, ok)
	assert.True(t, gcs.UseServiceAccountKey)
	require.NotNil(t, gcs.ServiceAccountJsonKey)
	assert.True(t, gcs.ServiceAccountJsonKey.HasValue)
	assert.Equal(t, "my-project", gcs.Project)
}

func TestFeedConstructorsStillRequireCredentials(t *testing.T) {
	_, err := NewS3Feed("s3", "", nil, false)
	assert.Error(t, err)

	_, err = NewAwsElasticContainerRegistry("ecr", "", nil, "us-east-1", nil)
	assert.Error(t, err)

	_, err = NewAzureContainerRegistry("acr", "bob", core.NewSensitiveValue(""), nil)
	assert.Error(t, err)

	_, err = NewGcsStorageFeed("gcs", false, nil, "", nil)
	assert.Error(t, err)
}
