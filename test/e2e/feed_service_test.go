package e2e

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/client"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
)

func AssertEqualFeeds(t *testing.T, expected feeds.IFeed, actual feeds.IFeed) {
	// equality cannot be determined through a direct comparison (below)
	// because APIs like GetByPartialName do not include the fields,
	// LastModifiedBy and LastModifiedOn
	//
	// assert.EqualValues(expected, actual)
	//
	// this statement (above) is expected to succeed, but it fails due to these
	// missing fields

	// IResource
	assert.Equal(t, expected.GetID(), actual.GetID())

	// IFeed
	assert.Equal(t, expected.GetFeedType(), actual.GetFeedType())
	assert.Equal(t, expected.GetName(), actual.GetName())
	assert.Equal(t, expected.GetPackageAcquisitionLocationOptions(), actual.GetPackageAcquisitionLocationOptions())
	assert.Equal(t, expected.GetPassword(), actual.GetPassword())
	assert.Equal(t, expected.GetSpaceID(), actual.GetSpaceID())
	assert.Equal(t, expected.GetUsername(), actual.GetUsername())

	// TODO: compare remaining values
}

func CreateTestAwsElasticContainerRegistry(t *testing.T, client *client.Client) feeds.IFeed {
	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	// the feed client validates the input parameters and attempts to make a
	// connection to the Elastic Container Registry (ECR) -- therefore, a valid
	// set of credentials (i.e. access key, secret key) must be provided along
	// with a valid region (i.e. "ap-southeast-2")

	accessKey := "access-key"
	secretKey := core.NewSensitiveValue("secret-key")
	region := "ap-southeast-2"

	feed, err := feeds.NewAwsElasticContainerRegistry(internal.GetRandomName(), accessKey, secretKey, region, nil)
	require.NoError(t, err)

	resource, err := client.Feeds.Add(feed)
	require.NoError(t, err)

	return resource
}

func CreateTestGitHubRepositoryFeed(t *testing.T, client *client.Client) feeds.IFeed {
	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	feed, err := feeds.NewGitHubRepositoryFeed(internal.GetRandomName())
	require.NoError(t, err)

	resource, err := client.Feeds.Add(feed)
	require.NoError(t, err)

	return resource
}

func CreateTestHelmFeed(t *testing.T, client *client.Client) feeds.IFeed {
	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	feed, err := feeds.NewHelmFeed(internal.GetRandomName())
	require.NoError(t, err)

	resource, err := client.Feeds.Add(feed)
	require.NoError(t, err)

	return resource
}

func CreateTestMavenFeed(t *testing.T, client *client.Client) feeds.IFeed {
	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	feed, err := feeds.NewMavenFeed(internal.GetRandomName())
	require.NoError(t, err)

	resource, err := client.Feeds.Add(feed)
	require.NoError(t, err)

	return resource
}

func CreateTestNuGetFeed(t *testing.T, client *client.Client) feeds.IFeed {
	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	feed, err := feeds.NewNuGetFeed(internal.GetRandomName(), "https://api.nuget.org/v3/index.json")
	require.NoError(t, err)

	resource, err := client.Feeds.Add(feed)
	require.NoError(t, err)

	return resource
}

func CreateTestS3Feed(t *testing.T, client *client.Client) feeds.IFeed {
	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	name := "S3_FeedName"
	accessKey := "access-key"
	secretKey := core.NewSensitiveValue("secret-key")

	feed, err := feeds.NewS3Feed(name, accessKey, secretKey, false)
	require.NoError(t, err)

	resource, err := client.Feeds.Add(feed)
	require.NoError(t, err)

	return resource
}

func DeleteTestFeed(t *testing.T, client *client.Client, feed feeds.IFeed) {
	require.NotNil(t, feed)

	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	// built-in feeds cannot be deleted
	if feed.GetFeedType() != feeds.FeedTypeBuiltIn && feed.GetFeedType() != feeds.FeedTypeOctopusProject {
		err := client.Feeds.DeleteByID(feed.GetID())
		require.NoError(t, err)

		// verify the delete operation was successful
		deletedFeed, err := client.Feeds.GetByID(feed.GetID())
		require.Error(t, err)
		require.Nil(t, deletedFeed)
	}
}

func TestFeedServiceAdd(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	// the following code is commented out due to the validation conducted by
	// the feed client

	// feed := CreateTestAwsElasticContainerRegistry(t, client)
	// require.NotNil(t, feed)
	// defer DeleteTestFeed(t, client, feed)

	feed := CreateTestGitHubRepositoryFeed(t, client)
	require.NotNil(t, feed)
	defer DeleteTestFeed(t, client, feed)

	feed = CreateTestHelmFeed(t, client)
	require.NotNil(t, feed)
	defer DeleteTestFeed(t, client, feed)

	feed = CreateTestMavenFeed(t, client)
	require.NotNil(t, feed)
	defer DeleteTestFeed(t, client, feed)

	feed = CreateTestNuGetFeed(t, client)
	require.NotNil(t, feed)
	defer DeleteTestFeed(t, client, feed)

	feed = CreateTestS3Feed(t, client)
	require.NotNil(t, feed)
	defer DeleteTestFeed(t, client, feed)
}

func TestFeedServiceCRUD(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	gitHubRepositoryFeed := CreateTestGitHubRepositoryFeed(t, client).(*feeds.GitHubRepositoryFeed)
	require.NotNil(t, gitHubRepositoryFeed)
	defer DeleteTestFeed(t, client, gitHubRepositoryFeed)

	actual, err := client.Feeds.GetByID(gitHubRepositoryFeed.GetID())
	require.NoError(t, err)
	AssertEqualFeeds(t, gitHubRepositoryFeed, actual)

	name := internal.GetRandomName()
	gitHubRepositoryFeed.SetName(name)

	actual, err = client.Feeds.Update(gitHubRepositoryFeed)
	require.NoError(t, err)
	AssertEqualFeeds(t, gitHubRepositoryFeed, actual)

	gitHubRepositoryFeed = actual.(*feeds.GitHubRepositoryFeed)
	require.NotNil(t, gitHubRepositoryFeed)

	expected := CreateTestHelmFeed(t, client)
	require.NotNil(t, expected)
	defer DeleteTestFeed(t, client, expected)

	actual, err = client.Feeds.GetByID(expected.GetID())
	require.NoError(t, err)
	AssertEqualFeeds(t, expected, actual)

	name = internal.GetRandomName()
	expected.SetName(name)

	actual, err = client.Feeds.Update(expected)
	require.NoError(t, err)
	AssertEqualFeeds(t, expected, actual)

	expected = CreateTestMavenFeed(t, client)
	require.NotNil(t, expected)
	defer DeleteTestFeed(t, client, expected)

	actual, err = client.Feeds.GetByID(expected.GetID())
	require.NoError(t, err)
	AssertEqualFeeds(t, expected, actual)

	name = internal.GetRandomName()
	expected.SetName(name)

	actual, err = client.Feeds.Update(expected)
	require.NoError(t, err)
	AssertEqualFeeds(t, expected, actual)

	expected = CreateTestNuGetFeed(t, client)
	require.NotNil(t, expected)
	defer DeleteTestFeed(t, client, expected)

	actual, err = client.Feeds.GetByID(expected.GetID())
	require.NoError(t, err)
	AssertEqualFeeds(t, expected, actual)

	name = internal.GetRandomName()
	expected.SetName(name)

	actual, err = client.Feeds.Update(expected)
	require.NoError(t, err)
	AssertEqualFeeds(t, expected, actual)

	expected = CreateTestS3Feed(t, client)
	require.NotNil(t, expected)
	defer DeleteTestFeed(t, client, expected)

	actual, err = client.Feeds.GetByID(expected.GetID())
	require.NoError(t, err)
	AssertEqualFeeds(t, expected, actual)

	name = internal.GetRandomName()
	expected.SetName(name)

	actual, err = client.Feeds.Update(expected)
	require.NoError(t, err)
	AssertEqualFeeds(t, expected, actual)
}

// TODO: fix test
// func TestFeedServiceDeleteAll(t *testing.T) {
// 	client := getOctopusClient()
// 	require.NotNil(t, client)

// 	feeds, err := client.Feeds.GetAll()
// 	require.NotNil(t, feeds)
// 	require.NoError(t, err)

// 	for _, feed := range feeds {
// 		defer DeleteTestFeed(t, client, feed)
// 	}
// }

func TestFeedServiceGetAll(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	count := 10

	for i := 0; i < count; i++ {
		feed := CreateTestNuGetFeed(t, client)
		require.NotNil(t, feed)
		defer DeleteTestFeed(t, client, feed)
	}

	feeds, err := client.Feeds.GetAll()
	require.NotNil(t, feeds)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(feeds), count)
}

func TestFeedServiceGetBuiltInFeedStatistics(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	builtInFeedStatistics, err := client.Feeds.GetBuiltInFeedStatistics()
	require.NotNil(t, builtInFeedStatistics)
	require.NoError(t, err)
}

func TestFeedServiceGetByID(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	id := internal.GetRandomName()
	feed, err := client.Feeds.GetByID(id)
	require.Error(t, err)
	require.Nil(t, feed)
}

func TestFeedServiceSearchPackages(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	feed := CreateTestGitHubRepositoryFeed(t, client)
	require.NotNil(t, feed)
	defer DeleteTestFeed(t, client, feed)

	searchPackagesQuery := feeds.SearchPackagesQuery{
		Term: "ngnix",
		Take: 10,
	}

	packageDescriptions, err := client.Feeds.SearchPackages(feed, searchPackagesQuery)
	require.NotNil(t, packageDescriptions)
	require.NoError(t, err)
}

func TestFeedServiceSearchPackageVersions(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	feed := CreateTestNuGetFeed(t, client)
	require.NotNil(t, feed)

	packageDescriptions, err := client.Feeds.SearchPackages(feed, feeds.SearchPackagesQuery{
		Term: "OctopusTools",
	})
	require.NotNil(t, packageDescriptions)
	require.NoError(t, err)

	for _, v := range packageDescriptions.Items {
		packageVersions, err := client.Feeds.SearchPackageVersions(v, feeds.SearchPackageVersionsQuery{
			FeedID:    feed.GetID(),
			PackageID: v.ID,
		})
		require.NotNil(t, packageVersions)
		require.NoError(t, err)
	}
}

// === NEW ===

func TestFeedServiceCRUD_NewClient(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	gitHubRepositoryFeed := CreateTestGitHubRepositoryFeed_NewClient(t, client).(*feeds.GitHubRepositoryFeed)
	require.NotNil(t, gitHubRepositoryFeed)
	defer DeleteTestFeed_NewClient(t, client, gitHubRepositoryFeed)

	actual, err := feeds.GetByID(client, gitHubRepositoryFeed.SpaceID, gitHubRepositoryFeed.GetID())
	require.NoError(t, err)
	AssertEqualFeeds(t, gitHubRepositoryFeed, actual)

	name := internal.GetRandomName()
	gitHubRepositoryFeed.SetName(name)

	actual, err = feeds.Update(client, gitHubRepositoryFeed)
	require.NoError(t, err)
	AssertEqualFeeds(t, gitHubRepositoryFeed, actual)

	gitHubRepositoryFeed = actual.(*feeds.GitHubRepositoryFeed)
	require.NotNil(t, gitHubRepositoryFeed)

	expected := CreateTestHelmFeed_NewClient(t, client)
	require.NotNil(t, expected)
	defer DeleteTestFeed_NewClient(t, client, expected)

	actual, err = feeds.GetByID(client, expected.GetSpaceID(), expected.GetID())
	require.NoError(t, err)
	AssertEqualFeeds(t, expected, actual)

	name = internal.GetRandomName()
	expected.SetName(name)

	actual, err = feeds.Update(client, expected)
	require.NoError(t, err)
	AssertEqualFeeds(t, expected, actual)

	expected = CreateTestMavenFeed_NewClient(t, client)
	require.NotNil(t, expected)
	defer DeleteTestFeed_NewClient(t, client, expected)

	actual, err = feeds.GetByID(client, expected.GetSpaceID(), expected.GetID())
	require.NoError(t, err)
	AssertEqualFeeds(t, expected, actual)

	name = internal.GetRandomName()
	expected.SetName(name)

	actual, err = feeds.Update(client, expected)
	require.NoError(t, err)
	AssertEqualFeeds(t, expected, actual)

	expected = CreateTestNuGetFeed_NewClient(t, client)
	require.NotNil(t, expected)
	defer DeleteTestFeed_NewClient(t, client, expected)

	actual, err = feeds.GetByID(client, expected.GetSpaceID(), expected.GetID())
	require.NoError(t, err)
	AssertEqualFeeds(t, expected, actual)

	name = internal.GetRandomName()
	expected.SetName(name)

	actual, err = feeds.Update(client, expected)
	require.NoError(t, err)
	AssertEqualFeeds(t, expected, actual)
}

func CreateTestGitHubRepositoryFeed_NewClient(t *testing.T, client *client.Client) feeds.IFeed {
	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	feed, err := feeds.NewGitHubRepositoryFeed(internal.GetRandomName())
	require.NoError(t, err)

	resource, err := feeds.Add(client, feed)
	require.NoError(t, err)

	return resource
}

func CreateTestHelmFeed_NewClient(t *testing.T, client *client.Client) feeds.IFeed {
	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	feed, err := feeds.NewHelmFeed(internal.GetRandomName())
	require.NoError(t, err)

	resource, err := feeds.Add(client, feed)
	require.NoError(t, err)

	return resource
}

func CreateTestMavenFeed_NewClient(t *testing.T, client *client.Client) feeds.IFeed {
	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	feed, err := feeds.NewMavenFeed(internal.GetRandomName())
	require.NoError(t, err)

	resource, err := feeds.Add(client, feed)
	require.NoError(t, err)

	return resource
}

func CreateTestNuGetFeed_NewClient(t *testing.T, client *client.Client) feeds.IFeed {
	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	feed, err := feeds.NewNuGetFeed(internal.GetRandomName(), "https://api.nuget.org/v3/index.json")
	require.NoError(t, err)

	resource, err := feeds.Add(client, feed)
	require.NoError(t, err)

	return resource
}

func DeleteTestFeed_NewClient(t *testing.T, client *client.Client, feed feeds.IFeed) {
	require.NotNil(t, feed)

	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	// built-in feeds cannot be deleted
	if feed.GetFeedType() != feeds.FeedTypeBuiltIn && feed.GetFeedType() != feeds.FeedTypeOctopusProject {
		err := client.Feeds.DeleteByID(feed.GetID())
		require.NoError(t, err)

		// verify the delete operation was successful
		deletedFeed, err := feeds.GetByID(client, feed.GetSpaceID(), feed.GetID())
		require.Error(t, err)
		require.Nil(t, deletedFeed)
	}
}

// TestFeedServiceGetByIDWithoutCredentials reads back feeds that the server
// stores without the credentials the client constructors require on create.
func TestFeedServiceGetByIDWithoutCredentials(t *testing.T) {
	octopusClient := getOctopusClient()
	require.NotNil(t, octopusClient)
	spaceID := octopusClient.GetSpaceID()

	testCases := []struct {
		feedType feeds.FeedType
		payload  map[string]any
		check    func(t *testing.T, feed feeds.IFeed)
	}{
		{
			feedType: feeds.FeedTypeAwsElasticContainerRegistry,
			payload:  map[string]any{"Region": "us-east-1", "UseMachineCredentials": true},
			check: func(t *testing.T, feed feeds.IFeed) {
				ecr := feed.(*feeds.AwsElasticContainerRegistry)
				assert.Equal(t, "us-east-1", ecr.Region)
				assert.True(t, ecr.UseMachineCredentials)
				assert.Empty(t, ecr.AccessKey)
				assert.Nil(t, ecr.OidcAuthentication)
			},
		},
		{
			feedType: feeds.FeedTypeAzureContainerRegistry,
			payload:  map[string]any{"FeedUri": "https://example.azurecr.io", "Username": "username-only"},
			check: func(t *testing.T, feed feeds.IFeed) {
				acr := feed.(*feeds.AzureContainerRegistry)
				assert.Equal(t, "https://example.azurecr.io", acr.FeedURI)
				assert.Equal(t, "username-only", acr.GetUsername())
				require.NotNil(t, acr.GetPassword())
				assert.False(t, acr.GetPassword().HasValue)
			},
		},
		{
			feedType: feeds.FeedTypeGcsStorage,
			payload:  map[string]any{"UseServiceAccountKey": false},
			check: func(t *testing.T, feed feeds.IFeed) {
				gcs := feed.(*feeds.GcsStorageFeed)
				assert.False(t, gcs.UseServiceAccountKey)
				assert.Nil(t, gcs.ServiceAccountJsonKey)
				assert.Nil(t, gcs.OidcAuthentication)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(string(tc.feedType), func(t *testing.T) {
			name := internal.GetRandomName()
			tc.payload["Name"] = name
			tc.payload["FeedType"] = tc.feedType

			// created through the raw API because the client constructors
			// reject these feeds
			created, err := newclient.Post[feeds.FeedResource](octopusClient.HttpSession(), "/api/"+spaceID+"/feeds", tc.payload)
			require.NoError(t, err)
			t.Cleanup(func() {
				require.NoError(t, feeds.DeleteByID(octopusClient, spaceID, created.GetID()))
			})

			feed, err := feeds.GetByID(octopusClient, spaceID, created.GetID())
			require.NoError(t, err)
			require.NotNil(t, feed)
			assert.Equal(t, tc.feedType, feed.GetFeedType())
			assert.Equal(t, name, feed.GetName())
			tc.check(t, feed)

			found, err := feeds.Get(octopusClient, spaceID, feeds.FeedsQuery{IDs: []string{created.GetID()}})
			require.NoError(t, err)
			require.Len(t, found.Items, 1)
			assert.Equal(t, created.GetID(), found.Items[0].GetID())
		})
	}
}
