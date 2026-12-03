package e2e

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubfeeds"
)

type platformHubFeedTestCase struct {
	feedType feeds.FeedType
	// create returns a new feed with a unique name.
	create func(t *testing.T, name string) platformhubfeeds.IPlatformHubFeed
	// assertCreated checks the fields of the created feed.
	assertCreated func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed)
	// modify changes the feed before it is updated.
	modify func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed)
	// assertUpdated checks the fields of the updated feed.
	assertUpdated func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed)
}

func platformHubFeedTestCases() []platformHubFeedTestCase {
	return []platformHubFeedTestCase{
		{
			feedType: feeds.FeedTypeArtifactoryGeneric,
			create: func(t *testing.T, name string) platformhubfeeds.IPlatformHubFeed {
				feed, err := platformhubfeeds.NewPlatformHubArtifactoryGenericFeed(name, "https://example.jfrog.io", "generic-local")
				require.NoError(t, err)
				feed.Username = "user"
				feed.Password = core.NewSensitiveValue("password")
				feed.LayoutRegex = "x.*"
				return feed
			},
			assertCreated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubArtifactoryGenericFeed)
				assert.Equal(t, "https://example.jfrog.io", f.FeedURI)
				assert.Equal(t, "generic-local", f.Repository)
				assert.Equal(t, "user", f.Username)
				assert.Equal(t, "x.*", f.LayoutRegex)
				assertSensitiveValueSet(t, f.Password)
			},
			modify: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubArtifactoryGenericFeed)
				f.Repository = "generic-remote"
			},
			assertUpdated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubArtifactoryGenericFeed)
				assert.Equal(t, "generic-remote", f.Repository)
				assertSensitiveValueSet(t, f.Password)
			},
		},
		{
			feedType: feeds.FeedTypeAwsElasticContainerRegistry,
			create: func(t *testing.T, name string) platformhubfeeds.IPlatformHubFeed {
				feed, err := platformhubfeeds.NewPlatformHubAwsElasticContainerRegistryFeed(name, "us-east-1", false)
				require.NoError(t, err)
				feed.AccessKey = "access-key"
				feed.SecretKey = core.NewSensitiveValue("secret-key")
				return feed
			},
			assertCreated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubAwsElasticContainerRegistryFeed)
				assert.Equal(t, "us-east-1", f.Region)
				assert.Equal(t, "access-key", f.AccessKey)
				assert.False(t, f.UseMachineCredentials)
				assert.Nil(t, f.OidcAuthentication)
				assertSensitiveValueSet(t, f.SecretKey)
			},
			modify: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubAwsElasticContainerRegistryFeed)
				f.AccessKey = ""
				f.SecretKey = nil
				f.OidcAuthentication = &feeds.AwsElasticContainerRegistryOidcAuthentication{
					Audience:        "sts.amazonaws.com",
					RoleArn:         "arn:aws:iam::123456789012:role/ecr",
					SessionDuration: "3600",
					SubjectKeys:     []string{"space", "feed"},
				}
			},
			assertUpdated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubAwsElasticContainerRegistryFeed)
				assert.Empty(t, f.AccessKey)
				assert.Equal(t, &feeds.AwsElasticContainerRegistryOidcAuthentication{
					Audience:        "sts.amazonaws.com",
					RoleArn:         "arn:aws:iam::123456789012:role/ecr",
					SessionDuration: "3600",
					SubjectKeys:     []string{"space", "feed"},
				}, f.OidcAuthentication)
			},
		},
		{
			feedType: feeds.FeedTypeAzureContainerRegistry,
			create: func(t *testing.T, name string) platformhubfeeds.IPlatformHubFeed {
				feed, err := platformhubfeeds.NewPlatformHubAzureContainerRegistryFeed(name, "https://example.azurecr.io")
				require.NoError(t, err)
				feed.Username = "user"
				feed.Password = core.NewSensitiveValue("password")
				feed.DownloadAttempts = 3
				feed.DownloadRetryBackoffSeconds = 7
				return feed
			},
			assertCreated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubAzureContainerRegistryFeed)
				assert.Equal(t, "https://example.azurecr.io", f.FeedURI)
				assert.Equal(t, "user", f.Username)
				assert.Equal(t, 3, f.DownloadAttempts)
				assert.Equal(t, 7, f.DownloadRetryBackoffSeconds)
				assertSensitiveValueSet(t, f.Password)
			},
			modify: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubAzureContainerRegistryFeed)
				f.Username = ""
				f.Password = nil
				f.OidcAuthentication = &feeds.AzureContainerRegistryOidcAuthentication{
					Audience:    "api://AzureADTokenExchange",
					ClientId:    "client-id",
					SubjectKeys: []string{"space"},
					TenantId:    "tenant-id",
				}
			},
			assertUpdated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubAzureContainerRegistryFeed)
				assert.Equal(t, &feeds.AzureContainerRegistryOidcAuthentication{
					Audience:    "api://AzureADTokenExchange",
					ClientId:    "client-id",
					SubjectKeys: []string{"space"},
					TenantId:    "tenant-id",
				}, f.OidcAuthentication)
				assertSensitiveValueNotSet(t, f.Password)
			},
		},
		{
			feedType: feeds.FeedTypeDocker,
			create: func(t *testing.T, name string) platformhubfeeds.IPlatformHubFeed {
				feed, err := platformhubfeeds.NewPlatformHubDockerFeed(name, "https://index.docker.io")
				require.NoError(t, err)
				feed.APIVersion = "v2"
				feed.RegistryPath = "library"
				feed.Username = "user"
				feed.Password = core.NewSensitiveValue("password")
				return feed
			},
			assertCreated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubDockerFeed)
				assert.Equal(t, "https://index.docker.io", f.FeedURI)
				assert.Equal(t, "v2", f.APIVersion)
				assert.Equal(t, "library", f.RegistryPath)
				assert.Equal(t, 5, f.DownloadAttempts)
				assert.Equal(t, 10, f.DownloadRetryBackoffSeconds)
				assertSensitiveValueSet(t, f.Password)
			},
			modify: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubDockerFeed)
				f.DownloadAttempts = 2
				f.DownloadRetryBackoffSeconds = 0
				f.RegistryPath = "other"
			},
			assertUpdated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubDockerFeed)
				assert.Equal(t, 2, f.DownloadAttempts)
				assert.Equal(t, 0, f.DownloadRetryBackoffSeconds)
				assert.Equal(t, "other", f.RegistryPath)
				assertSensitiveValueSet(t, f.Password)
			},
		},
		{
			feedType: feeds.FeedTypeGcsStorage,
			create: func(t *testing.T, name string) platformhubfeeds.IPlatformHubFeed {
				feed, err := platformhubfeeds.NewPlatformHubGcsStorageFeed(name, true)
				require.NoError(t, err)
				feed.ServiceAccountJsonKey = core.NewSensitiveValue(`{"type":"service_account"}`)
				feed.Project = "my-project"
				return feed
			},
			assertCreated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubGcsStorageFeed)
				assert.True(t, f.UseServiceAccountKey)
				assert.Equal(t, "my-project", f.Project)
				assert.Nil(t, f.OidcAuthentication)
				assertSensitiveValueSet(t, f.ServiceAccountJsonKey)
			},
			modify: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubGcsStorageFeed)
				f.UseServiceAccountKey = false
				f.ServiceAccountJsonKey = nil
				f.OidcAuthentication = &feeds.GoogleContainerRegistryOidcAuthentication{
					Audience:    "audience",
					SubjectKeys: []string{"space"},
				}
			},
			assertUpdated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubGcsStorageFeed)
				assert.False(t, f.UseServiceAccountKey)
				assert.Equal(t, &feeds.GoogleContainerRegistryOidcAuthentication{
					Audience:    "audience",
					SubjectKeys: []string{"space"},
				}, f.OidcAuthentication)
			},
		},
		uriFeedTestCase(feeds.FeedTypeGitHub, "https://api.github.com", func(name, uri string) (platformhubfeeds.IPlatformHubFeed, error) {
			feed, err := platformhubfeeds.NewPlatformHubGitHubFeed(name, uri)
			if err == nil {
				feed.Username = "user"
				feed.Password = core.NewSensitiveValue("password")
			}
			return feed, err
		}),
		{
			feedType: feeds.FeedTypeGoogleContainerRegistry,
			create: func(t *testing.T, name string) platformhubfeeds.IPlatformHubFeed {
				feed, err := platformhubfeeds.NewPlatformHubGoogleContainerRegistryFeed(name, "https://gcr.io")
				require.NoError(t, err)
				feed.OidcAuthentication = &feeds.GoogleContainerRegistryOidcAuthentication{
					Audience:    "audience",
					SubjectKeys: []string{"space", "feed"},
				}
				return feed
			},
			assertCreated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubGoogleContainerRegistryFeed)
				assert.Equal(t, "https://gcr.io", f.FeedURI)
				assert.Equal(t, &feeds.GoogleContainerRegistryOidcAuthentication{
					Audience:    "audience",
					SubjectKeys: []string{"space", "feed"},
				}, f.OidcAuthentication)
				assertSensitiveValueNotSet(t, f.Password)
			},
			modify: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubGoogleContainerRegistryFeed)
				f.OidcAuthentication = nil
				f.Username = "_json_key"
				f.Password = core.NewSensitiveValue("{}")
			},
			assertUpdated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubGoogleContainerRegistryFeed)
				assert.Nil(t, f.OidcAuthentication)
				assert.Equal(t, "_json_key", f.Username)
				assertSensitiveValueSet(t, f.Password)
			},
		},
		uriFeedTestCase(feeds.FeedTypeHelm, "https://charts.example.com", func(name, uri string) (platformhubfeeds.IPlatformHubFeed, error) {
			feed, err := platformhubfeeds.NewPlatformHubHelmFeed(name, uri)
			if err == nil {
				feed.Username = "user"
				feed.Password = core.NewSensitiveValue("password")
			}
			return feed, err
		}),
		uriFeedTestCase(feeds.FeedTypeMaven, "https://repo.maven.apache.org/maven2/", func(name, uri string) (platformhubfeeds.IPlatformHubFeed, error) {
			feed, err := platformhubfeeds.NewPlatformHubMavenFeed(name, uri)
			if err == nil {
				feed.Username = "user"
				feed.Password = core.NewSensitiveValue("password")
			}
			return feed, err
		}),
		uriFeedTestCase(feeds.FeedTypeNpm, "https://registry.npmjs.org", func(name, uri string) (platformhubfeeds.IPlatformHubFeed, error) {
			feed, err := platformhubfeeds.NewPlatformHubNpmFeed(name, uri)
			if err == nil {
				feed.Username = "user"
				feed.Password = core.NewSensitiveValue("password")
			}
			return feed, err
		}),
		{
			feedType: feeds.FeedTypeNuGet,
			create: func(t *testing.T, name string) platformhubfeeds.IPlatformHubFeed {
				feed, err := platformhubfeeds.NewPlatformHubNuGetFeed(name, "https://api.nuget.org/v3/index.json")
				require.NoError(t, err)
				feed.EnhancedMode = true
				feed.Username = "user"
				feed.Password = core.NewSensitiveValue("password")
				return feed
			},
			assertCreated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubNuGetFeed)
				assert.Equal(t, "https://api.nuget.org/v3/index.json", f.FeedURI)
				assert.True(t, f.EnhancedMode)
				assert.Equal(t, 5, f.DownloadAttempts)
				assert.Equal(t, 10, f.DownloadRetryBackoffSeconds)
				assertSensitiveValueSet(t, f.Password)
			},
			modify: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubNuGetFeed)
				f.EnhancedMode = false
				f.DownloadAttempts = 3
			},
			assertUpdated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubNuGetFeed)
				assert.False(t, f.EnhancedMode)
				assert.Equal(t, 3, f.DownloadAttempts)
				assertSensitiveValueSet(t, f.Password)
			},
		},
		uriFeedTestCase(feeds.FeedTypeOCIRegistry, "oci://registry-1.docker.io", func(name, uri string) (platformhubfeeds.IPlatformHubFeed, error) {
			feed, err := platformhubfeeds.NewPlatformHubOciRegistryFeed(name, uri)
			if err == nil {
				feed.Username = "user"
				feed.Password = core.NewSensitiveValue("password")
			}
			return feed, err
		}),
		uriFeedTestCase(feeds.FeedTypePyPI, "https://pypi.org", func(name, uri string) (platformhubfeeds.IPlatformHubFeed, error) {
			feed, err := platformhubfeeds.NewPlatformHubPyPiFeed(name, uri)
			if err == nil {
				feed.Username = "user"
				feed.Password = core.NewSensitiveValue("password")
			}
			return feed, err
		}),
		{
			feedType: feeds.FeedTypeS3,
			create: func(t *testing.T, name string) platformhubfeeds.IPlatformHubFeed {
				feed, err := platformhubfeeds.NewPlatformHubS3Feed(name, false)
				require.NoError(t, err)
				feed.AccessKey = "access-key"
				feed.SecretKey = core.NewSensitiveValue("secret-key")
				feed.Region = "us-west-2"
				return feed
			},
			assertCreated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubS3Feed)
				assert.False(t, f.UseMachineCredentials)
				assert.Equal(t, "access-key", f.AccessKey)
				assert.Equal(t, "us-west-2", f.Region)
				assertSensitiveValueSet(t, f.SecretKey)
			},
			modify: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubS3Feed)
				f.UseMachineCredentials = true
				f.AccessKey = ""
				f.SecretKey = nil
				f.Region = ""
			},
			assertUpdated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
				f := feed.(*platformhubfeeds.PlatformHubS3Feed)
				assert.True(t, f.UseMachineCredentials)
				assert.Empty(t, f.AccessKey)
				assert.Empty(t, f.Region)
			},
		},
	}
}

// uriFeedTestCase builds a test case for the feed types that only have a feed
// URI and username/password credentials (plus optional download retries).
func uriFeedTestCase(feedType feeds.FeedType, feedURI string, newFeed func(name string, feedURI string) (platformhubfeeds.IPlatformHubFeed, error)) platformHubFeedTestCase {
	updatedURI := feedURI + "/updated"

	return platformHubFeedTestCase{
		feedType: feedType,
		create: func(t *testing.T, name string) platformhubfeeds.IPlatformHubFeed {
			feed, err := newFeed(name, feedURI)
			require.NoError(t, err)
			return feed
		},
		assertCreated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
			resource, err := platformhubfeeds.ToPlatformHubFeedResource(feed)
			require.NoError(t, err)
			assert.Equal(t, feedURI, resource.FeedURI)
			assert.Equal(t, "user", resource.Username)
			assertSensitiveValueSet(t, resource.Password)
		},
		modify: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
			switch f := feed.(type) {
			case *platformhubfeeds.PlatformHubGitHubFeed:
				f.FeedURI = updatedURI
			case *platformhubfeeds.PlatformHubHelmFeed:
				f.FeedURI = updatedURI
			case *platformhubfeeds.PlatformHubMavenFeed:
				f.FeedURI = updatedURI
			case *platformhubfeeds.PlatformHubNpmFeed:
				f.FeedURI = updatedURI
			case *platformhubfeeds.PlatformHubOciRegistryFeed:
				f.FeedURI = updatedURI
			case *platformhubfeeds.PlatformHubPyPiFeed:
				f.FeedURI = updatedURI
			default:
				require.Failf(t, "unexpected feed type", "%T", feed)
			}
		},
		assertUpdated: func(t *testing.T, feed platformhubfeeds.IPlatformHubFeed) {
			resource, err := platformhubfeeds.ToPlatformHubFeedResource(feed)
			require.NoError(t, err)
			assert.Equal(t, updatedURI, resource.FeedURI)
			assert.Equal(t, "user", resource.Username)
			assertSensitiveValueSet(t, resource.Password)
		},
	}
}

func assertSensitiveValueSet(t *testing.T, value *core.SensitiveValue) {
	require.NotNil(t, value)
	assert.True(t, value.HasValue)
	assert.Nil(t, value.NewValue)
}

func assertSensitiveValueNotSet(t *testing.T, value *core.SensitiveValue) {
	if value != nil {
		assert.False(t, value.HasValue)
	}
}

func deleteTestPlatformHubFeed(t *testing.T, client newclient.Client, id string) {
	err := platformhubfeeds.Delete(client, id)
	assert.NoError(t, err)

	deleted, err := platformhubfeeds.GetByID(client, id)
	assert.Error(t, err)
	assert.Nil(t, deleted)
}

func TestPlatformHubFeedServiceCRUD(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	testCases := platformHubFeedTestCases()
	require.Len(t, testCases, 14)

	for _, tc := range testCases {
		t.Run(string(tc.feedType), func(t *testing.T) {
			name := internal.GetRandomName()

			created, err := platformhubfeeds.Add(client, tc.create(t, name))
			require.NoError(t, err)
			require.NotNil(t, created)
			require.NotEmpty(t, created.GetID())
			defer deleteTestPlatformHubFeed(t, client, created.GetID())

			assert.Equal(t, tc.feedType, created.GetFeedType())
			assert.Equal(t, name, created.GetName())
			assert.NotEmpty(t, created.GetSlug())
			assert.NotEmpty(t, created.GetPackageAcquisitionLocationOptions())
			tc.assertCreated(t, created)

			fetched, err := platformhubfeeds.GetByID(client, created.GetID())
			require.NoError(t, err)
			assert.Equal(t, created.GetID(), fetched.GetID())
			assert.Equal(t, created.GetSlug(), fetched.GetSlug())
			tc.assertCreated(t, fetched)

			updatedName := internal.GetRandomName()
			fetched.SetName(updatedName)
			tc.modify(t, fetched)

			updated, err := platformhubfeeds.Update(client, fetched)
			require.NoError(t, err)
			assert.Equal(t, created.GetID(), updated.GetID())
			assert.Equal(t, updatedName, updated.GetName())
			tc.assertUpdated(t, updated)

			refetched, err := platformhubfeeds.GetByID(client, created.GetID())
			require.NoError(t, err)
			assert.Equal(t, updatedName, refetched.GetName())
			tc.assertUpdated(t, refetched)

			listed, err := platformhubfeeds.List(client, platformhubfeeds.PlatformHubFeedsQuery{
				FeedTypes: []feeds.FeedType{tc.feedType},
				IDs:       []string{created.GetID()},
			})
			require.NoError(t, err)
			require.Len(t, listed.Items, 1)
			assert.Equal(t, created.GetID(), listed.Items[0].GetID())
			assert.Equal(t, tc.feedType, listed.Items[0].GetFeedType())
		})
	}
}

func TestPlatformHubFeedServiceList(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	prefix := "ph-feed-list-" + getShortRandomName()
	var ids []string
	for _, suffix := range []string{"-a", "-b", "-c"} {
		feed, err := platformhubfeeds.NewPlatformHubHelmFeed(prefix+suffix, "https://charts.example.com")
		require.NoError(t, err)
		created, err := platformhubfeeds.Add(client, feed)
		require.NoError(t, err)
		ids = append(ids, created.GetID())
		defer deleteTestPlatformHubFeed(t, client, created.GetID())
	}

	all, err := platformhubfeeds.List(client, platformhubfeeds.PlatformHubFeedsQuery{PartialName: prefix})
	require.NoError(t, err)
	assert.Equal(t, 3, all.TotalResults)
	require.Len(t, all.Items, 3)

	page, err := platformhubfeeds.List(client, platformhubfeeds.PlatformHubFeedsQuery{PartialName: prefix, Skip: 1, Take: 1})
	require.NoError(t, err)
	assert.Equal(t, 3, page.TotalResults)
	assert.Equal(t, 1, page.ItemsPerPage)
	require.Len(t, page.Items, 1)

	byName, err := platformhubfeeds.List(client, platformhubfeeds.PlatformHubFeedsQuery{Name: prefix + "-b"})
	require.NoError(t, err)
	require.Len(t, byName.Items, 1)
	assert.Equal(t, ids[1], byName.Items[0].GetID())

	byIDs, err := platformhubfeeds.List(client, platformhubfeeds.PlatformHubFeedsQuery{IDs: []string{ids[0], ids[2]}})
	require.NoError(t, err)
	require.Len(t, byIDs.Items, 2)

	byOtherType, err := platformhubfeeds.List(client, platformhubfeeds.PlatformHubFeedsQuery{PartialName: prefix, FeedTypes: []feeds.FeedType{feeds.FeedTypeDocker}})
	require.NoError(t, err)
	assert.Empty(t, byOtherType.Items)
}

func TestPlatformHubFeedServiceRejectsUnsupportedFeedTypes(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	for _, feedType := range []feeds.FeedType{feeds.FeedTypeBuiltIn, feeds.FeedTypeOctopusProject} {
		created, err := platformhubfeeds.Add(client, platformhubfeeds.NewPlatformHubFeedResource(internal.GetRandomName(), feedType))
		assert.Error(t, err)
		assert.Nil(t, created)
	}
}
