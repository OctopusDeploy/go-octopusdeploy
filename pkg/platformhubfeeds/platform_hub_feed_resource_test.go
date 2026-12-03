package platformhubfeeds

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
)

// Responses captured from GET /api/platformhub/feeds/{id} on Octopus Server 2026.4.
var serverFeedResponses = map[feeds.FeedType]string{
	feeds.FeedTypeArtifactoryGeneric:          `{"FeedType":"ArtifactoryGeneric","FeedUri":"https://example.jfrog.io","Repository":"repo","Username":"u","Password":{"HasValue":true,"NewValue":null,"Hint":null},"LayoutRegex":"x.*","Id":"Feeds-1","Name":"artifactory","Slug":"artifactory","LastModifiedBy":"admin","LastModifiedOn":"2026-12-03T02:30:01.861+00:00","PackageAcquisitionLocationOptions":["Server","ExecutionTarget"]}`,
	feeds.FeedTypeAwsElasticContainerRegistry: `{"FeedType":"AwsElasticContainerRegistry","Region":"us-east-1","AccessKey":null,"SecretKey":null,"OidcAuthentication":{"SessionDuration":"3600","Audience":"aud","RoleArn":"arn:aws:iam::1:role/x","SubjectKeys":["space","feed"]},"UseMachineCredentials":false,"Id":"Feeds-2","Name":"ecr","Slug":"ecr","LastModifiedBy":null,"LastModifiedOn":"2026-12-03T02:30:01.861+00:00","PackageAcquisitionLocationOptions":["ExecutionTarget","NotAcquired"]}`,
	feeds.FeedTypeAzureContainerRegistry:      `{"FeedType":"AzureContainerRegistry","OidcAuthentication":{"ClientId":"c","TenantId":"t","Audience":"aud","SubjectKeys":["space"]},"DownloadAttempts":3,"DownloadRetryBackoffSeconds":7,"ApiVersion":"v2","RegistryPath":"rp","FeedUri":"https://x.azurecr.io","Username":"","Password":{"HasValue":false,"NewValue":null,"Hint":null},"Id":"Feeds-3","Name":"acr","Slug":"acr","LastModifiedBy":"admin","LastModifiedOn":"2026-12-03T02:30:01.861+00:00","PackageAcquisitionLocationOptions":["ExecutionTarget","NotAcquired"]}`,
	feeds.FeedTypeDocker:                      `{"FeedType":"Docker","DownloadAttempts":4,"DownloadRetryBackoffSeconds":0,"ApiVersion":"v2","RegistryPath":"rp","FeedUri":"https://index.docker.io","Username":"u","Password":{"HasValue":true,"NewValue":null,"Hint":null},"Id":"Feeds-4","Name":"docker","Slug":"docker","LastModifiedBy":"admin","LastModifiedOn":"2026-12-03T02:30:01.861+00:00","PackageAcquisitionLocationOptions":["ExecutionTarget","NotAcquired"]}`,
	feeds.FeedTypeGcsStorage:                  `{"FeedType":"GcsStorage","UseServiceAccountKey":true,"ServiceAccountJsonKey":{"HasValue":true,"NewValue":null,"Hint":null},"Project":"proj","OidcAuthentication":null,"DownloadAttempts":5,"DownloadRetryBackoffSeconds":10,"Id":"Feeds-5","Name":"gcs","Slug":"gcs","LastModifiedBy":"admin","LastModifiedOn":"2026-12-03T02:30:01.861+00:00","PackageAcquisitionLocationOptions":["Server","ExecutionTarget"]}`,
	feeds.FeedTypeGitHub:                      `{"FeedType":"GitHub","FeedUri":"https://api.github.com","Username":"u","Password":{"HasValue":true,"NewValue":null,"Hint":null},"DownloadAttempts":5,"DownloadRetryBackoffSeconds":10,"Id":"Feeds-6","Name":"github","Slug":"github","LastModifiedBy":"admin","LastModifiedOn":"2026-12-03T02:30:01.861+00:00","PackageAcquisitionLocationOptions":["Server","ExecutionTarget"]}`,
	feeds.FeedTypeGoogleContainerRegistry:     `{"FeedType":"GoogleContainerRegistry","OidcAuthentication":{"Audience":"aud","SubjectKeys":["space"]},"DownloadAttempts":5,"DownloadRetryBackoffSeconds":10,"ApiVersion":"","RegistryPath":"","FeedUri":"https://gcr.io","Username":"","Password":{"HasValue":false,"NewValue":null,"Hint":null},"Id":"Feeds-7","Name":"gcr","Slug":"gcr","LastModifiedBy":"admin","LastModifiedOn":"2026-12-03T02:30:01.861+00:00","PackageAcquisitionLocationOptions":["ExecutionTarget","NotAcquired"]}`,
	feeds.FeedTypeHelm:                        `{"FeedType":"Helm","FeedUri":"https://charts.example.com","Username":"u","Password":{"HasValue":true,"NewValue":null,"Hint":null},"Id":"Feeds-8","Name":"helm","Slug":"helm","LastModifiedBy":"admin","LastModifiedOn":"2026-12-03T02:30:01.861+00:00","PackageAcquisitionLocationOptions":["ExecutionTarget","Server","NotAcquired"]}`,
	feeds.FeedTypeMaven:                       `{"FeedType":"Maven","FeedUri":"https://repo.maven.apache.org/maven2/","Username":"","Password":{"HasValue":false,"NewValue":null,"Hint":null},"DownloadAttempts":5,"DownloadRetryBackoffSeconds":10,"Id":"Feeds-9","Name":"maven","Slug":"maven","LastModifiedBy":"admin","LastModifiedOn":"2026-12-03T02:30:01.861+00:00","PackageAcquisitionLocationOptions":["Server","ExecutionTarget"]}`,
	feeds.FeedTypeNpm:                         `{"FeedType":"Npm","FeedUri":"https://registry.npmjs.org","Username":"","Password":{"HasValue":false,"NewValue":null,"Hint":null},"DownloadAttempts":5,"DownloadRetryBackoffSeconds":10,"Id":"Feeds-10","Name":"npm","Slug":"npm","LastModifiedBy":"admin","LastModifiedOn":"2026-12-03T02:30:01.861+00:00","PackageAcquisitionLocationOptions":["Server","ExecutionTarget"]}`,
	feeds.FeedTypeNuGet:                       `{"FeedType":"NuGet","FeedUri":"https://api.nuget.org/v3/index.json","Username":"","Password":{"HasValue":false,"NewValue":null,"Hint":null},"DownloadAttempts":5,"DownloadRetryBackoffSeconds":10,"EnhancedMode":true,"Id":"Feeds-11","Name":"nuget","Slug":"nuget","LastModifiedBy":"admin","LastModifiedOn":"2026-12-03T02:30:01.861+00:00","PackageAcquisitionLocationOptions":["Server","ExecutionTarget"]}`,
	feeds.FeedTypeOCIRegistry:                 `{"FeedType":"OciRegistry","FeedUri":"oci://registry-1.docker.io","Username":"","Password":{"HasValue":false,"NewValue":null,"Hint":null},"Id":"Feeds-12","Name":"oci","Slug":"oci","LastModifiedBy":"admin","LastModifiedOn":"2026-12-03T02:30:01.861+00:00","PackageAcquisitionLocationOptions":["Server","ExecutionTarget"]}`,
	feeds.FeedTypePyPI:                        `{"FeedType":"PyPi","DownloadAttempts":5,"DownloadRetryBackoffSeconds":10,"FeedUri":"https://pypi.org","Username":"","Password":{"HasValue":false,"NewValue":null,"Hint":null},"Id":"Feeds-13","Name":"pypi","Slug":"pypi","LastModifiedBy":"admin","LastModifiedOn":"2026-12-03T02:30:01.861+00:00","PackageAcquisitionLocationOptions":["Server","ExecutionTarget"]}`,
	feeds.FeedTypeS3:                          `{"FeedType":"S3","UseMachineCredentials":false,"AccessKey":"AK","SecretKey":{"HasValue":true,"NewValue":null,"Hint":null},"Region":"us-west-2","Endpoint":"https://s3.example.com","Id":"Feeds-14","Name":"s3","Slug":"s3","LastModifiedBy":"admin","LastModifiedOn":"2026-12-03T02:30:01.861+00:00","PackageAcquisitionLocationOptions":["Server","ExecutionTarget"]}`,
}

func TestPlatformHubFeedResourceRoundTrip(t *testing.T) {
	require.Len(t, serverFeedResponses, 14)

	for feedType, payload := range serverFeedResponses {
		t.Run(string(feedType), func(t *testing.T) {
			var resource PlatformHubFeedResource
			require.NoError(t, json.Unmarshal([]byte(payload), &resource))
			require.Equal(t, feedType, resource.GetFeedType())

			feed, err := resource.ToPlatformHubFeed()
			require.NoError(t, err)
			require.NotNil(t, feed)
			require.Equal(t, feedType, feed.GetFeedType())
			require.Equal(t, resource.GetID(), feed.GetID())
			require.Equal(t, resource.GetName(), feed.GetName())
			require.Equal(t, resource.GetSlug(), feed.GetSlug())
			require.Equal(t, resource.GetPackageAcquisitionLocationOptions(), feed.GetPackageAcquisitionLocationOptions())
			require.Equal(t, resource.GetModifiedOn(), feed.GetModifiedOn())
			require.NotNil(t, feed.GetModifiedOn())

			converted, err := ToPlatformHubFeedResource(feed)
			require.NoError(t, err)
			require.Equal(t, &resource, converted)
		})
	}
}

func TestToPlatformHubFeedConcreteTypes(t *testing.T) {
	unmarshal := func(feedType feeds.FeedType) IPlatformHubFeed {
		var resource PlatformHubFeedResource
		require.NoError(t, json.Unmarshal([]byte(serverFeedResponses[feedType]), &resource))
		feed, err := resource.ToPlatformHubFeed()
		require.NoError(t, err)
		return feed
	}

	artifactory, ok := unmarshal(feeds.FeedTypeArtifactoryGeneric).(*PlatformHubArtifactoryGenericFeed)
	require.True(t, ok)
	require.Equal(t, "https://example.jfrog.io", artifactory.FeedURI)
	require.Equal(t, "repo", artifactory.Repository)
	require.Equal(t, "x.*", artifactory.LayoutRegex)
	require.Equal(t, "u", artifactory.Username)
	require.True(t, artifactory.Password.HasValue)

	ecr, ok := unmarshal(feeds.FeedTypeAwsElasticContainerRegistry).(*PlatformHubAwsElasticContainerRegistryFeed)
	require.True(t, ok)
	require.Equal(t, "us-east-1", ecr.Region)
	require.Empty(t, ecr.AccessKey)
	require.Nil(t, ecr.SecretKey)
	require.False(t, ecr.UseMachineCredentials)
	require.Equal(t, &feeds.AwsElasticContainerRegistryOidcAuthentication{
		Audience:        "aud",
		RoleArn:         "arn:aws:iam::1:role/x",
		SessionDuration: "3600",
		SubjectKeys:     []string{"space", "feed"},
	}, ecr.OidcAuthentication)

	acr, ok := unmarshal(feeds.FeedTypeAzureContainerRegistry).(*PlatformHubAzureContainerRegistryFeed)
	require.True(t, ok)
	require.Equal(t, "https://x.azurecr.io", acr.FeedURI)
	require.Equal(t, 3, acr.DownloadAttempts)
	require.Equal(t, 7, acr.DownloadRetryBackoffSeconds)
	require.Equal(t, "v2", acr.APIVersion)
	require.Equal(t, "rp", acr.RegistryPath)
	require.False(t, acr.Password.HasValue)
	require.Equal(t, &feeds.AzureContainerRegistryOidcAuthentication{
		Audience:    "aud",
		ClientId:    "c",
		SubjectKeys: []string{"space"},
		TenantId:    "t",
	}, acr.OidcAuthentication)

	docker, ok := unmarshal(feeds.FeedTypeDocker).(*PlatformHubDockerFeed)
	require.True(t, ok)
	require.Equal(t, 4, docker.DownloadAttempts)
	require.Equal(t, 0, docker.DownloadRetryBackoffSeconds)
	require.Equal(t, "u", docker.Username)
	require.True(t, docker.Password.HasValue)

	gcs, ok := unmarshal(feeds.FeedTypeGcsStorage).(*PlatformHubGcsStorageFeed)
	require.True(t, ok)
	require.True(t, gcs.UseServiceAccountKey)
	require.True(t, gcs.ServiceAccountJsonKey.HasValue)
	require.Equal(t, "proj", gcs.Project)
	require.Nil(t, gcs.OidcAuthentication)

	gitHub, ok := unmarshal(feeds.FeedTypeGitHub).(*PlatformHubGitHubFeed)
	require.True(t, ok)
	require.Equal(t, "https://api.github.com", gitHub.FeedURI)

	gcr, ok := unmarshal(feeds.FeedTypeGoogleContainerRegistry).(*PlatformHubGoogleContainerRegistryFeed)
	require.True(t, ok)
	require.Equal(t, &feeds.GoogleContainerRegistryOidcAuthentication{
		Audience:    "aud",
		SubjectKeys: []string{"space"},
	}, gcr.OidcAuthentication)

	helm, ok := unmarshal(feeds.FeedTypeHelm).(*PlatformHubHelmFeed)
	require.True(t, ok)
	require.Equal(t, "https://charts.example.com", helm.FeedURI)

	_, ok = unmarshal(feeds.FeedTypeMaven).(*PlatformHubMavenFeed)
	require.True(t, ok)

	_, ok = unmarshal(feeds.FeedTypeNpm).(*PlatformHubNpmFeed)
	require.True(t, ok)

	nuGet, ok := unmarshal(feeds.FeedTypeNuGet).(*PlatformHubNuGetFeed)
	require.True(t, ok)
	require.True(t, nuGet.EnhancedMode)

	_, ok = unmarshal(feeds.FeedTypeOCIRegistry).(*PlatformHubOciRegistryFeed)
	require.True(t, ok)

	_, ok = unmarshal(feeds.FeedTypePyPI).(*PlatformHubPyPiFeed)
	require.True(t, ok)

	s3, ok := unmarshal(feeds.FeedTypeS3).(*PlatformHubS3Feed)
	require.True(t, ok)
	require.Equal(t, "AK", s3.AccessKey)
	require.True(t, s3.SecretKey.HasValue)
	require.Equal(t, "us-west-2", s3.Region)
	require.Equal(t, "https://s3.example.com", s3.Endpoint)
}

func TestToPlatformHubFeedInvalid(t *testing.T) {
	var resource *PlatformHubFeedResource
	feed, err := resource.ToPlatformHubFeed()
	require.Nil(t, feed)
	require.Error(t, err)

	resource = NewPlatformHubFeedResource("", feeds.FeedTypeDocker)
	feed, err = resource.ToPlatformHubFeed()
	require.Nil(t, feed)
	require.Error(t, err)

	resource = NewPlatformHubFeedResource(internal.GetRandomName(), "")
	feed, err = resource.ToPlatformHubFeed()
	require.Nil(t, feed)
	require.Error(t, err)

	for _, feedType := range []feeds.FeedType{feeds.FeedTypeBuiltIn, feeds.FeedTypeOctopusProject, "Unknown"} {
		resource = NewPlatformHubFeedResource(internal.GetRandomName(), feedType)
		feed, err = resource.ToPlatformHubFeed()
		require.Nil(t, feed)
		require.Error(t, err)
	}

	// a feed type that requires a feed URI fails without one
	resource = NewPlatformHubFeedResource(internal.GetRandomName(), feeds.FeedTypeHelm)
	feed, err = resource.ToPlatformHubFeed()
	require.Nil(t, feed)
	require.Error(t, err)
}

func TestToPlatformHubFeedResource(t *testing.T) {
	resource, err := ToPlatformHubFeedResource(nil)
	require.Nil(t, resource)
	require.Error(t, err)

	name := internal.GetRandomName()
	password := core.NewSensitiveValue(internal.GetRandomName())

	dockerFeed, err := NewPlatformHubDockerFeed(name, "https://index.docker.io")
	require.NoError(t, err)
	dockerFeed.ID = "Feeds-1"
	dockerFeed.Slug = "docker"
	dockerFeed.Username = "user"
	dockerFeed.Password = password

	resource, err = ToPlatformHubFeedResource(dockerFeed)
	require.NoError(t, err)
	require.Equal(t, feeds.FeedTypeDocker, resource.FeedType)
	require.Equal(t, name, resource.Name)
	require.Equal(t, "Feeds-1", resource.ID)
	require.Equal(t, "docker", resource.Slug)
	require.Equal(t, "https://index.docker.io", resource.FeedURI)
	require.Equal(t, 5, resource.DownloadAttempts)
	require.Equal(t, 10, resource.DownloadRetryBackoffSeconds)
	require.Equal(t, "user", resource.Username)
	require.Equal(t, password, resource.Password)

	// conversion of a resource returns it as-is
	converted, err := ToPlatformHubFeedResource(resource)
	require.NoError(t, err)
	require.Same(t, resource, converted)

	ecrFeed, err := NewPlatformHubAwsElasticContainerRegistryFeed(name, "us-east-1", false)
	require.NoError(t, err)
	ecrFeed.OidcAuthentication = &feeds.AwsElasticContainerRegistryOidcAuthentication{RoleArn: "arn", Audience: "aud"}

	resource, err = ToPlatformHubFeedResource(ecrFeed)
	require.NoError(t, err)
	require.Equal(t, feeds.NewAwsOidcAuthentication("", "aud", "arn", nil), resource.OidcAuthentication)

	acrFeed, err := NewPlatformHubAzureContainerRegistryFeed(name, "https://x.azurecr.io")
	require.NoError(t, err)
	acrFeed.OidcAuthentication = &feeds.AzureContainerRegistryOidcAuthentication{ClientId: "c", TenantId: "t"}

	resource, err = ToPlatformHubFeedResource(acrFeed)
	require.NoError(t, err)
	require.Equal(t, "https://x.azurecr.io", resource.FeedURI)
	require.Equal(t, feeds.NewAzureOidcAuthentication("c", "t", "", nil), resource.OidcAuthentication)

	gcsFeed, err := NewPlatformHubGcsStorageFeed(name, false)
	require.NoError(t, err)
	gcsFeed.OidcAuthentication = &feeds.GoogleContainerRegistryOidcAuthentication{Audience: "aud"}

	resource, err = ToPlatformHubFeedResource(gcsFeed)
	require.NoError(t, err)
	require.False(t, resource.UseServiceAccountKey)
	require.Equal(t, feeds.NewGoogleOidcAuthentication("aud", nil), resource.OidcAuthentication)
}
