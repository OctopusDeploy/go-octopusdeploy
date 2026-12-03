package feeds

import (
	"errors"
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/resources"
)

func ToFeed(feedResource *FeedResource) (IFeed, error) {
	if IsNil(feedResource) {
		return nil, internal.CreateInvalidParameterError("ToFeed", "feedResource")
	}

	if err := feedResource.Validate(); err != nil {
		return nil, err
	}

	var feed IFeed

	switch feedResource.GetFeedType() {
	case FeedTypeAwsElasticContainerRegistry:
		var awsOidc *AwsElasticContainerRegistryOidcAuthentication
		if feedResource.OidcAuthentication != nil {
			if aws, ok := feedResource.OidcAuthentication.GetAWS(); ok {
				awsOidc = aws
			}
		}
		// Built directly rather than with NewAwsElasticContainerRegistry: the
		// server stores feeds that the constructor's create-time checks reject,
		// such as one using machine credentials with no access key.
		feed = &AwsElasticContainerRegistry{
			AccessKey:             feedResource.AccessKey,
			Region:                feedResource.Region,
			SecretKey:             feedResource.SecretKey,
			OidcAuthentication:    awsOidc,
			UseMachineCredentials: feedResource.UseMachineCredentials,
			feed:                  *newFeed(feedResource.GetName(), FeedTypeAwsElasticContainerRegistry),
		}
	case FeedTypeAzureContainerRegistry:
		var azureOidc *AzureContainerRegistryOidcAuthentication
		if feedResource.OidcAuthentication != nil {
			if azure, ok := feedResource.OidcAuthentication.GetAzure(); ok {
				azureOidc = azure
			}
		}
		// Built directly rather than with NewAzureContainerRegistry so a
		// username without a password, which the server accepts, can be read.
		feed = &AzureContainerRegistry{
			OidcAuthentication:      azureOidc,
			DockerContainerRegistry: *toDockerContainerRegistry(feedResource),
		}
	case FeedTypeBuiltIn:
		builtInFeed, err := NewBuiltInFeed(feedResource.GetName())
		if err != nil {
			return nil, err
		}
		builtInFeed.DeletePackagesAssociatedWithReleases = feedResource.DeletePackagesAssociatedWithReleases
		builtInFeed.DeleteUnreleasedPackagesAfterDays = feedResource.DeleteUnreleasedPackagesAfterDays
		builtInFeed.DownloadAttempts = feedResource.DownloadAttempts
		builtInFeed.DownloadRetryBackoffSeconds = feedResource.DownloadRetryBackoffSeconds
		builtInFeed.IsBuiltInRepoSyncEnabled = feedResource.IsBuiltInRepoSyncEnabled
		feed = builtInFeed
	case FeedTypeDocker:
		dockerContainerRegistry, err := NewDockerContainerRegistry(feedResource.GetName())
		if err != nil {
			return nil, err
		}
		dockerContainerRegistry.APIVersion = feedResource.APIVersion
		dockerContainerRegistry.DownloadAttempts = feedResource.DownloadAttempts
		dockerContainerRegistry.DownloadRetryBackoffSeconds = feedResource.DownloadRetryBackoffSeconds
		dockerContainerRegistry.FeedURI = feedResource.FeedURI
		dockerContainerRegistry.RegistryPath = feedResource.RegistryPath
		feed = dockerContainerRegistry
	case FeedTypeGitHub:
		gitHubRepositoryFeed, err := NewGitHubRepositoryFeed(feedResource.GetName())
		if err != nil {
			return nil, err
		}
		gitHubRepositoryFeed.DownloadAttempts = feedResource.DownloadAttempts
		gitHubRepositoryFeed.DownloadRetryBackoffSeconds = feedResource.DownloadRetryBackoffSeconds
		gitHubRepositoryFeed.FeedURI = feedResource.FeedURI
		feed = gitHubRepositoryFeed
	case FeedTypeGoogleContainerRegistry:
		var googleOidc *GoogleContainerRegistryOidcAuthentication
		if feedResource.OidcAuthentication != nil {
			if google, ok := feedResource.OidcAuthentication.GetGoogle(); ok {
				googleOidc = google
			}
		}
		// Built directly rather than with NewGoogleContainerRegistry so a
		// username without a password, which the server accepts, can be read.
		feed = &GoogleContainerRegistry{
			OidcAuthentication:      googleOidc,
			DockerContainerRegistry: *toDockerContainerRegistry(feedResource),
		}
	case FeedTypeHelm:
		helmFeed, err := NewHelmFeed(feedResource.GetName())
		if err != nil {
			return nil, err
		}
		helmFeed.FeedURI = feedResource.FeedURI
		feed = helmFeed
	case FeedTypeMaven:
		mavenFeed, err := NewMavenFeed(feedResource.GetName())
		if err != nil {
			return nil, err
		}
		mavenFeed.DownloadAttempts = feedResource.DownloadAttempts
		mavenFeed.DownloadRetryBackoffSeconds = feedResource.DownloadRetryBackoffSeconds
		mavenFeed.FeedURI = feedResource.FeedURI
		feed = mavenFeed
	case FeedTypeNpm:
		npmFeed, err := NewNpmFeed(feedResource.GetName(), feedResource.FeedURI)
		if err != nil {
			return nil, err
		}
		npmFeed.DownloadAttempts = feedResource.DownloadAttempts
		npmFeed.DownloadRetryBackoffSeconds = feedResource.DownloadRetryBackoffSeconds
		npmFeed.FeedURI = feedResource.FeedURI
		feed = npmFeed
	case FeedTypeNuGet:
		nuGetFeed, err := NewNuGetFeed(feedResource.GetName(), feedResource.FeedURI)
		if err != nil {
			return nil, err
		}
		nuGetFeed.DownloadAttempts = feedResource.DownloadAttempts
		nuGetFeed.DownloadRetryBackoffSeconds = feedResource.DownloadRetryBackoffSeconds
		nuGetFeed.EnhancedMode = feedResource.EnhancedMode
		nuGetFeed.FeedURI = feedResource.FeedURI
		feed = nuGetFeed
	case FeedTypeOctopusProject:
		octopusProjectFeed, err := NewOctopusProjectFeed(feedResource.GetName())
		if err != nil {
			return nil, err
		}
		feed = octopusProjectFeed
	case FeedTypeArtifactoryGeneric:
		artifactoryGenericFeed, err := NewArtifactoryGenericFeed(feedResource.GetName())
		artifactoryGenericFeed.LayoutRegex = feedResource.LayoutRegex
		artifactoryGenericFeed.Repository = feedResource.Repository
		artifactoryGenericFeed.FeedURI = feedResource.FeedURI
		if err != nil {
			return nil, err
		}
		feed = artifactoryGenericFeed
	case FeedTypeS3:
		// Built directly rather than with NewS3Feed so a feed stored without
		// keys can still be read.
		feed = &S3Feed{
			AccessKey:             feedResource.AccessKey,
			SecretKey:             feedResource.SecretKey,
			UseMachineCredentials: feedResource.UseMachineCredentials,
			feed:                  *newFeed(feedResource.GetName(), FeedTypeS3),
		}
	case FeedTypeGcsStorage:
		var googleOidc *GoogleContainerRegistryOidcAuthentication
		if feedResource.OidcAuthentication != nil {
			if google, ok := feedResource.OidcAuthentication.GetGoogle(); ok {
				googleOidc = google
			}
		}
		// Built directly rather than with NewGcsStorageFeed so a feed with
		// neither a service account key nor OIDC, which the server accepts,
		// can be read.
		feed = &GcsStorageFeed{
			UseServiceAccountKey:        feedResource.UseServiceAccountKey,
			ServiceAccountJsonKey:       feedResource.ServiceAccountJsonKey,
			Project:                     feedResource.Project,
			OidcAuthentication:          googleOidc,
			DownloadAttempts:            feedResource.DownloadAttempts,
			DownloadRetryBackoffSeconds: feedResource.DownloadRetryBackoffSeconds,
			feed:                        *newFeed(feedResource.GetName(), FeedTypeGcsStorage),
		}
	case FeedTypeOCIRegistry:
		ociFeed, err := NewOCIRegistryFeed(feedResource.GetName())
		if err != nil {
			return nil, err
		}
		ociFeed.FeedURI = feedResource.FeedURI
		feed = ociFeed
	case FeedTypePyPI:
		pyPiFeed, err := NewPyPiFeed(feedResource.GetName(), feedResource.FeedURI)
		if err != nil {
			return nil, err
		}
		pyPiFeed.DownloadAttempts = feedResource.DownloadAttempts
		pyPiFeed.DownloadRetryBackoffSeconds = feedResource.DownloadRetryBackoffSeconds
		pyPiFeed.FeedURI = feedResource.FeedURI
		feed = pyPiFeed
	default:
		return nil, errors.New("unknown feed type: " + fmt.Sprint(feedResource.GetFeedType()))
	}

	feed.SetID(feedResource.GetID())
	feed.SetLinks(feedResource.GetLinks())
	feed.SetModifiedBy(feedResource.GetModifiedBy())
	feed.SetModifiedOn(feedResource.GetModifiedOn())
	feed.SetPackageAcquisitionLocationOptions(feedResource.GetPackageAcquisitionLocationOptions())
	feed.SetPassword(feedResource.GetPassword())
	feed.SetSpaceID(feedResource.GetSpaceID())
	feed.SetUsername(feedResource.GetUsername())

	return feed, nil
}

// toDockerContainerRegistry maps the Docker registry fields shared by the
// container registry feed types without applying create-time validation.
func toDockerContainerRegistry(feedResource *FeedResource) *DockerContainerRegistry {
	return &DockerContainerRegistry{
		APIVersion:                  feedResource.APIVersion,
		DownloadAttempts:            feedResource.DownloadAttempts,
		DownloadRetryBackoffSeconds: feedResource.DownloadRetryBackoffSeconds,
		FeedURI:                     feedResource.FeedURI,
		RegistryPath:                feedResource.RegistryPath,
		feed:                        *newFeed(feedResource.GetName(), feedResource.GetFeedType()),
	}
}

func ToFeeds(feedResources *resources.Resources[*FeedResource]) *Feeds {
	return &Feeds{
		Items:        ToFeedArray(feedResources.Items),
		PagedResults: feedResources.PagedResults,
	}
}

func ToFeedResource(feed IFeed) (*FeedResource, error) {
	if IsNil(feed) {
		return nil, internal.CreateInvalidParameterError("ToFeedResource", "feed")
	}

	// conversion unnecessary if input feed is *FeedResource
	if v, ok := feed.(*FeedResource); ok {
		return v, nil
	}

	feedResource := NewFeedResource(feed.GetName(), feed.GetFeedType())

	switch feedResource.GetFeedType() {
	case FeedTypeAwsElasticContainerRegistry:
		awsElasticContainerRegistry := feed.(*AwsElasticContainerRegistry)
		feedResource.AccessKey = awsElasticContainerRegistry.AccessKey
		feedResource.Region = awsElasticContainerRegistry.Region
		feedResource.SecretKey = awsElasticContainerRegistry.SecretKey
		feedResource.UseMachineCredentials = awsElasticContainerRegistry.UseMachineCredentials
		if awsElasticContainerRegistry.OidcAuthentication != nil {
			feedResource.OidcAuthentication = NewAwsOidcAuthentication(
				awsElasticContainerRegistry.OidcAuthentication.SessionDuration,
				awsElasticContainerRegistry.OidcAuthentication.Audience,
				awsElasticContainerRegistry.OidcAuthentication.RoleArn,
				awsElasticContainerRegistry.OidcAuthentication.SubjectKeys,
			)
		}
	case FeedTypeAzureContainerRegistry:
		azureContainerRegistry := feed.(*AzureContainerRegistry)
		feedResource.APIVersion = azureContainerRegistry.APIVersion
		feedResource.DownloadAttempts = azureContainerRegistry.DownloadAttempts
		feedResource.DownloadRetryBackoffSeconds = azureContainerRegistry.DownloadRetryBackoffSeconds
		feedResource.FeedURI = azureContainerRegistry.FeedURI
		feedResource.RegistryPath = azureContainerRegistry.RegistryPath
		if azureContainerRegistry.OidcAuthentication != nil {
			feedResource.OidcAuthentication = NewAzureOidcAuthentication(
				azureContainerRegistry.OidcAuthentication.ClientId,
				azureContainerRegistry.OidcAuthentication.TenantId,
				azureContainerRegistry.OidcAuthentication.Audience,
				azureContainerRegistry.OidcAuthentication.SubjectKeys,
			)
		}
	case FeedTypeBuiltIn:
		builtInFeed := feed.(*BuiltInFeed)
		feedResource.DeletePackagesAssociatedWithReleases = builtInFeed.DeletePackagesAssociatedWithReleases
		feedResource.DeleteUnreleasedPackagesAfterDays = builtInFeed.DeleteUnreleasedPackagesAfterDays
		feedResource.DownloadAttempts = builtInFeed.DownloadAttempts
		feedResource.DownloadRetryBackoffSeconds = builtInFeed.DownloadRetryBackoffSeconds
		feedResource.IsBuiltInRepoSyncEnabled = builtInFeed.IsBuiltInRepoSyncEnabled
	case FeedTypeDocker:
		dockerContainerRegistry := feed.(*DockerContainerRegistry)
		feedResource.APIVersion = dockerContainerRegistry.APIVersion
		feedResource.DownloadAttempts = dockerContainerRegistry.DownloadAttempts
		feedResource.DownloadRetryBackoffSeconds = dockerContainerRegistry.DownloadRetryBackoffSeconds
		feedResource.FeedURI = dockerContainerRegistry.FeedURI
		feedResource.RegistryPath = dockerContainerRegistry.RegistryPath
	case FeedTypeGitHub:
		gitHubRepositoryFeed := feed.(*GitHubRepositoryFeed)
		feedResource.DownloadAttempts = gitHubRepositoryFeed.DownloadAttempts
		feedResource.DownloadRetryBackoffSeconds = gitHubRepositoryFeed.DownloadRetryBackoffSeconds
		feedResource.FeedURI = gitHubRepositoryFeed.FeedURI
	case FeedTypeGoogleContainerRegistry:
		googleContainerRegistry := feed.(*GoogleContainerRegistry)
		feedResource.APIVersion = googleContainerRegistry.APIVersion
		feedResource.DownloadAttempts = googleContainerRegistry.DownloadAttempts
		feedResource.DownloadRetryBackoffSeconds = googleContainerRegistry.DownloadRetryBackoffSeconds
		feedResource.FeedURI = googleContainerRegistry.FeedURI
		feedResource.RegistryPath = googleContainerRegistry.RegistryPath
		if googleContainerRegistry.OidcAuthentication != nil {
			feedResource.OidcAuthentication = NewGoogleOidcAuthentication(
				googleContainerRegistry.OidcAuthentication.Audience,
				googleContainerRegistry.OidcAuthentication.SubjectKeys,
			)
		}
	case FeedTypeHelm:
		helmFeed := feed.(*HelmFeed)
		feedResource.FeedURI = helmFeed.FeedURI
	case FeedTypeMaven:
		mavenFeed := feed.(*MavenFeed)
		feedResource.DownloadAttempts = mavenFeed.DownloadAttempts
		feedResource.DownloadRetryBackoffSeconds = mavenFeed.DownloadRetryBackoffSeconds
		feedResource.FeedURI = mavenFeed.FeedURI
	case FeedTypeNpm:
		npmFeed := feed.(*NpmFeed)
		feedResource.DownloadAttempts = npmFeed.DownloadAttempts
		feedResource.DownloadRetryBackoffSeconds = npmFeed.DownloadRetryBackoffSeconds
		feedResource.FeedURI = npmFeed.FeedURI
	case FeedTypeNuGet:
		nuGetFeed := feed.(*NuGetFeed)
		feedResource.DownloadAttempts = nuGetFeed.DownloadAttempts
		feedResource.DownloadRetryBackoffSeconds = nuGetFeed.DownloadRetryBackoffSeconds
		feedResource.EnhancedMode = nuGetFeed.EnhancedMode
		feedResource.FeedURI = nuGetFeed.FeedURI
	case FeedTypeArtifactoryGeneric:
		artifactoryGenericFeed := feed.(*ArtifactoryGenericFeed)
		feedResource.Repository = artifactoryGenericFeed.Repository
		feedResource.LayoutRegex = artifactoryGenericFeed.LayoutRegex
		feedResource.FeedURI = artifactoryGenericFeed.FeedURI
	case FeedTypeS3:
		s3Feed := feed.(*S3Feed)
		feedResource.AccessKey = s3Feed.AccessKey
		feedResource.SecretKey = s3Feed.SecretKey
		feedResource.UseMachineCredentials = s3Feed.UseMachineCredentials
	case FeedTypeGcsStorage:
		gcsFeed := feed.(*GcsStorageFeed)
		feedResource.DownloadAttempts = gcsFeed.DownloadAttempts
		feedResource.DownloadRetryBackoffSeconds = gcsFeed.DownloadRetryBackoffSeconds
		feedResource.UseServiceAccountKey = gcsFeed.UseServiceAccountKey
		feedResource.ServiceAccountJsonKey = gcsFeed.ServiceAccountJsonKey
		feedResource.Project = gcsFeed.Project
		if gcsFeed.OidcAuthentication != nil {
			feedResource.OidcAuthentication = NewGoogleOidcAuthentication(
				gcsFeed.OidcAuthentication.Audience,
				gcsFeed.OidcAuthentication.SubjectKeys,
			)
		}
	case FeedTypeOCIRegistry:
		ociFeed := feed.(*OCIRegistryFeed)
		feedResource.FeedURI = ociFeed.FeedURI
	case FeedTypePyPI:
		pyPiFeed := feed.(*PyPiFeed)
		feedResource.DownloadAttempts = pyPiFeed.DownloadAttempts
		feedResource.DownloadRetryBackoffSeconds = pyPiFeed.DownloadRetryBackoffSeconds
		feedResource.FeedURI = pyPiFeed.FeedURI
	case FeedTypeOctopusProject:
		// nothing to copy
	}

	feedResource.SetID(feed.GetID())
	feedResource.SetLinks(feed.GetLinks())
	feedResource.SetModifiedBy(feed.GetModifiedBy())
	feedResource.SetModifiedOn(feed.GetModifiedOn())
	feedResource.SetPackageAcquisitionLocationOptions(feed.GetPackageAcquisitionLocationOptions())
	feedResource.SetPassword(feed.GetPassword())
	feedResource.SetSpaceID(feed.GetSpaceID())
	feedResource.SetUsername(feed.GetUsername())

	return feedResource, nil
}

func ToFeedArray(feedResources []*FeedResource) []IFeed {
	items := []IFeed{}
	for _, feedResource := range feedResources {
		feed, err := ToFeed(feedResource)
		if err != nil {
			return nil
		}
		items = append(items, feed)
	}
	return items
}
