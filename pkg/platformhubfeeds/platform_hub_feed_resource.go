package platformhubfeeds

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/resources"
)

// PlatformHubFeedResource represents details for all Platform Hub feeds.
type PlatformHubFeedResource struct {
	FeedType                          feeds.FeedType            `json:"FeedType" validate:"required,oneof=ArtifactoryGeneric AwsElasticContainerRegistry AzureContainerRegistry Docker GcsStorage GitHub GoogleContainerRegistry Helm Maven Npm NuGet OciRegistry PyPi S3"`
	Name                              string                    `json:"Name" validate:"required,notblank"`
	Slug                              string                    `json:"Slug,omitempty"`
	PackageAcquisitionLocationOptions []string                  `json:"PackageAcquisitionLocationOptions,omitempty"`
	AccessKey                         string                    `json:"AccessKey,omitempty"`
	APIVersion                        string                    `json:"ApiVersion,omitempty"`
	DownloadAttempts                  int                       `json:"DownloadAttempts,omitempty"`
	DownloadRetryBackoffSeconds       int                       `json:"DownloadRetryBackoffSeconds"`
	Endpoint                          string                    `json:"Endpoint,omitempty"`
	EnhancedMode                      bool                      `json:"EnhancedMode,omitempty"`
	FeedURI                           string                    `json:"FeedUri,omitempty"`
	LayoutRegex                       string                    `json:"LayoutRegex,omitempty"`
	OidcAuthentication                *feeds.OidcAuthentication `json:"OidcAuthentication,omitempty"`
	Password                          *core.SensitiveValue      `json:"Password,omitempty"`
	Project                           string                    `json:"Project,omitempty"`
	Region                            string                    `json:"Region,omitempty"`
	RegistryPath                      string                    `json:"RegistryPath,omitempty"`
	Repository                        string                    `json:"Repository,omitempty"`
	SecretKey                         *core.SensitiveValue      `json:"SecretKey,omitempty"`
	ServiceAccountJsonKey             *core.SensitiveValue      `json:"ServiceAccountJsonKey,omitempty"`
	UseMachineCredentials             bool                      `json:"UseMachineCredentials,omitempty"`
	UseServiceAccountKey              bool                      `json:"UseServiceAccountKey,omitempty"`
	Username                          string                    `json:"Username,omitempty"`

	resources.Resource
}

// NewPlatformHubFeedResource creates and initializes a Platform Hub feed resource.
func NewPlatformHubFeedResource(name string, feedType feeds.FeedType) *PlatformHubFeedResource {
	return &PlatformHubFeedResource{
		FeedType: feedType,
		Name:     name,
		Resource: *resources.NewResource(),
	}
}

// GetFeedType returns the type of this feed resource.
func (r *PlatformHubFeedResource) GetFeedType() feeds.FeedType {
	return r.FeedType
}

// GetName returns the name of this feed resource.
func (r *PlatformHubFeedResource) GetName() string {
	return r.Name
}

// GetPackageAcquisitionLocationOptions returns the package acquisition location options of this feed resource.
func (r *PlatformHubFeedResource) GetPackageAcquisitionLocationOptions() []string {
	return r.PackageAcquisitionLocationOptions
}

// GetSlug returns the slug of this feed resource.
func (r *PlatformHubFeedResource) GetSlug() string {
	return r.Slug
}

// SetName sets the name of this feed resource.
func (r *PlatformHubFeedResource) SetName(name string) {
	r.Name = name
}

// SetPackageAcquisitionLocationOptions sets the package acquisition location options of this feed resource.
func (r *PlatformHubFeedResource) SetPackageAcquisitionLocationOptions(packageAcquisitionLocationOptions []string) {
	r.PackageAcquisitionLocationOptions = packageAcquisitionLocationOptions
}

// SetSlug sets the slug of this feed resource.
func (r *PlatformHubFeedResource) SetSlug(slug string) {
	r.Slug = slug
}

// Validate checks the state of the feed resource and returns an error if invalid.
func (r *PlatformHubFeedResource) Validate() error {
	return validate(r)
}

// ToPlatformHubFeed converts a PlatformHubFeedResource to the appropriate concrete feed type.
func (r *PlatformHubFeedResource) ToPlatformHubFeed() (IPlatformHubFeed, error) {
	if r == nil {
		return nil, internal.CreateInvalidParameterError("ToPlatformHubFeed", "PlatformHubFeedResource")
	}

	if err := r.Validate(); err != nil {
		return nil, err
	}

	var feed IPlatformHubFeed

	switch r.FeedType {
	case feeds.FeedTypeArtifactoryGeneric:
		artifactoryFeed, err := NewPlatformHubArtifactoryGenericFeed(r.Name, r.FeedURI, r.Repository)
		if err != nil {
			return nil, err
		}
		artifactoryFeed.LayoutRegex = r.LayoutRegex
		artifactoryFeed.Password = r.Password
		artifactoryFeed.Username = r.Username
		feed = artifactoryFeed
	case feeds.FeedTypeAwsElasticContainerRegistry:
		ecrFeed, err := NewPlatformHubAwsElasticContainerRegistryFeed(r.Name, r.Region, r.UseMachineCredentials)
		if err != nil {
			return nil, err
		}
		ecrFeed.AccessKey = r.AccessKey
		ecrFeed.SecretKey = r.SecretKey
		if r.OidcAuthentication != nil {
			ecrFeed.OidcAuthentication = &feeds.AwsElasticContainerRegistryOidcAuthentication{
				Audience:        r.OidcAuthentication.Audience,
				RoleArn:         r.OidcAuthentication.RoleArn,
				SessionDuration: r.OidcAuthentication.SessionDuration,
				SubjectKeys:     r.OidcAuthentication.SubjectKeys,
			}
		}
		feed = ecrFeed
	case feeds.FeedTypeAzureContainerRegistry:
		acrFeed, err := NewPlatformHubAzureContainerRegistryFeed(r.Name, r.FeedURI)
		if err != nil {
			return nil, err
		}
		r.copyToDockerFeed(&acrFeed.PlatformHubDockerFeed)
		if r.OidcAuthentication != nil {
			acrFeed.OidcAuthentication = &feeds.AzureContainerRegistryOidcAuthentication{
				Audience:    r.OidcAuthentication.Audience,
				ClientId:    r.OidcAuthentication.ClientId,
				SubjectKeys: r.OidcAuthentication.SubjectKeys,
				TenantId:    r.OidcAuthentication.TenantId,
			}
		}
		feed = acrFeed
	case feeds.FeedTypeDocker:
		dockerFeed, err := NewPlatformHubDockerFeed(r.Name, r.FeedURI)
		if err != nil {
			return nil, err
		}
		r.copyToDockerFeed(dockerFeed)
		feed = dockerFeed
	case feeds.FeedTypeGcsStorage:
		gcsFeed, err := NewPlatformHubGcsStorageFeed(r.Name, r.UseServiceAccountKey)
		if err != nil {
			return nil, err
		}
		gcsFeed.DownloadAttempts = r.DownloadAttempts
		gcsFeed.DownloadRetryBackoffSeconds = r.DownloadRetryBackoffSeconds
		gcsFeed.OidcAuthentication = toGoogleOidcAuthentication(r.OidcAuthentication)
		gcsFeed.Project = r.Project
		gcsFeed.ServiceAccountJsonKey = r.ServiceAccountJsonKey
		feed = gcsFeed
	case feeds.FeedTypeGitHub:
		gitHubFeed, err := NewPlatformHubGitHubFeed(r.Name, r.FeedURI)
		if err != nil {
			return nil, err
		}
		gitHubFeed.DownloadAttempts = r.DownloadAttempts
		gitHubFeed.DownloadRetryBackoffSeconds = r.DownloadRetryBackoffSeconds
		gitHubFeed.Password = r.Password
		gitHubFeed.Username = r.Username
		feed = gitHubFeed
	case feeds.FeedTypeGoogleContainerRegistry:
		gcrFeed, err := NewPlatformHubGoogleContainerRegistryFeed(r.Name, r.FeedURI)
		if err != nil {
			return nil, err
		}
		r.copyToDockerFeed(&gcrFeed.PlatformHubDockerFeed)
		gcrFeed.OidcAuthentication = toGoogleOidcAuthentication(r.OidcAuthentication)
		feed = gcrFeed
	case feeds.FeedTypeHelm:
		helmFeed, err := NewPlatformHubHelmFeed(r.Name, r.FeedURI)
		if err != nil {
			return nil, err
		}
		helmFeed.Password = r.Password
		helmFeed.Username = r.Username
		feed = helmFeed
	case feeds.FeedTypeMaven:
		mavenFeed, err := NewPlatformHubMavenFeed(r.Name, r.FeedURI)
		if err != nil {
			return nil, err
		}
		mavenFeed.DownloadAttempts = r.DownloadAttempts
		mavenFeed.DownloadRetryBackoffSeconds = r.DownloadRetryBackoffSeconds
		mavenFeed.Password = r.Password
		mavenFeed.Username = r.Username
		feed = mavenFeed
	case feeds.FeedTypeNpm:
		npmFeed, err := NewPlatformHubNpmFeed(r.Name, r.FeedURI)
		if err != nil {
			return nil, err
		}
		npmFeed.DownloadAttempts = r.DownloadAttempts
		npmFeed.DownloadRetryBackoffSeconds = r.DownloadRetryBackoffSeconds
		npmFeed.Password = r.Password
		npmFeed.Username = r.Username
		feed = npmFeed
	case feeds.FeedTypeNuGet:
		nuGetFeed, err := NewPlatformHubNuGetFeed(r.Name, r.FeedURI)
		if err != nil {
			return nil, err
		}
		nuGetFeed.DownloadAttempts = r.DownloadAttempts
		nuGetFeed.DownloadRetryBackoffSeconds = r.DownloadRetryBackoffSeconds
		nuGetFeed.EnhancedMode = r.EnhancedMode
		nuGetFeed.Password = r.Password
		nuGetFeed.Username = r.Username
		feed = nuGetFeed
	case feeds.FeedTypeOCIRegistry:
		ociFeed, err := NewPlatformHubOciRegistryFeed(r.Name, r.FeedURI)
		if err != nil {
			return nil, err
		}
		ociFeed.Password = r.Password
		ociFeed.Username = r.Username
		feed = ociFeed
	case feeds.FeedTypePyPI:
		pyPiFeed, err := NewPlatformHubPyPiFeed(r.Name, r.FeedURI)
		if err != nil {
			return nil, err
		}
		pyPiFeed.DownloadAttempts = r.DownloadAttempts
		pyPiFeed.DownloadRetryBackoffSeconds = r.DownloadRetryBackoffSeconds
		pyPiFeed.Password = r.Password
		pyPiFeed.Username = r.Username
		feed = pyPiFeed
	case feeds.FeedTypeS3:
		s3Feed, err := NewPlatformHubS3Feed(r.Name, r.UseMachineCredentials)
		if err != nil {
			return nil, err
		}
		s3Feed.AccessKey = r.AccessKey
		s3Feed.Endpoint = r.Endpoint
		s3Feed.Region = r.Region
		s3Feed.SecretKey = r.SecretKey
		feed = s3Feed
	default:
		return nil, internal.CreateInvalidParameterError("ToPlatformHubFeed", "FeedType")
	}

	feed.SetSlug(r.Slug)
	feed.SetPackageAcquisitionLocationOptions(r.PackageAcquisitionLocationOptions)
	feed.SetID(r.GetID())
	feed.SetLinks(r.GetLinks())
	feed.SetModifiedBy(r.GetModifiedBy())
	feed.SetModifiedOn(r.GetModifiedOn())

	return feed, nil
}

func (r *PlatformHubFeedResource) copyToDockerFeed(dockerFeed *PlatformHubDockerFeed) {
	dockerFeed.APIVersion = r.APIVersion
	dockerFeed.DownloadAttempts = r.DownloadAttempts
	dockerFeed.DownloadRetryBackoffSeconds = r.DownloadRetryBackoffSeconds
	dockerFeed.Password = r.Password
	dockerFeed.RegistryPath = r.RegistryPath
	dockerFeed.Username = r.Username
}

func (r *PlatformHubFeedResource) copyFromDockerFeed(dockerFeed *PlatformHubDockerFeed) {
	r.APIVersion = dockerFeed.APIVersion
	r.DownloadAttempts = dockerFeed.DownloadAttempts
	r.DownloadRetryBackoffSeconds = dockerFeed.DownloadRetryBackoffSeconds
	r.FeedURI = dockerFeed.FeedURI
	r.Password = dockerFeed.Password
	r.RegistryPath = dockerFeed.RegistryPath
	r.Username = dockerFeed.Username
}

func toGoogleOidcAuthentication(oidcAuthentication *feeds.OidcAuthentication) *feeds.GoogleContainerRegistryOidcAuthentication {
	if oidcAuthentication == nil {
		return nil
	}
	return &feeds.GoogleContainerRegistryOidcAuthentication{
		Audience:    oidcAuthentication.Audience,
		SubjectKeys: oidcAuthentication.SubjectKeys,
	}
}

func fromGoogleOidcAuthentication(oidcAuthentication *feeds.GoogleContainerRegistryOidcAuthentication) *feeds.OidcAuthentication {
	if oidcAuthentication == nil {
		return nil
	}
	return feeds.NewGoogleOidcAuthentication(oidcAuthentication.Audience, oidcAuthentication.SubjectKeys)
}

// ToPlatformHubFeedResource converts a concrete feed type to PlatformHubFeedResource.
func ToPlatformHubFeedResource(feed IPlatformHubFeed) (*PlatformHubFeedResource, error) {
	if feed == nil {
		return nil, internal.CreateInvalidParameterError("ToPlatformHubFeedResource", "PlatformHubFeed")
	}

	// conversion unnecessary if input feed is *PlatformHubFeedResource
	if v, ok := feed.(*PlatformHubFeedResource); ok {
		return v, nil
	}

	resource := NewPlatformHubFeedResource(feed.GetName(), feed.GetFeedType())

	switch typedFeed := feed.(type) {
	case *PlatformHubArtifactoryGenericFeed:
		resource.FeedURI = typedFeed.FeedURI
		resource.LayoutRegex = typedFeed.LayoutRegex
		resource.Password = typedFeed.Password
		resource.Repository = typedFeed.Repository
		resource.Username = typedFeed.Username
	case *PlatformHubAwsElasticContainerRegistryFeed:
		resource.AccessKey = typedFeed.AccessKey
		resource.Region = typedFeed.Region
		resource.SecretKey = typedFeed.SecretKey
		resource.UseMachineCredentials = typedFeed.UseMachineCredentials
		if typedFeed.OidcAuthentication != nil {
			resource.OidcAuthentication = feeds.NewAwsOidcAuthentication(
				typedFeed.OidcAuthentication.SessionDuration,
				typedFeed.OidcAuthentication.Audience,
				typedFeed.OidcAuthentication.RoleArn,
				typedFeed.OidcAuthentication.SubjectKeys)
		}
	case *PlatformHubAzureContainerRegistryFeed:
		resource.copyFromDockerFeed(&typedFeed.PlatformHubDockerFeed)
		if typedFeed.OidcAuthentication != nil {
			resource.OidcAuthentication = feeds.NewAzureOidcAuthentication(
				typedFeed.OidcAuthentication.ClientId,
				typedFeed.OidcAuthentication.TenantId,
				typedFeed.OidcAuthentication.Audience,
				typedFeed.OidcAuthentication.SubjectKeys)
		}
	case *PlatformHubDockerFeed:
		resource.copyFromDockerFeed(typedFeed)
	case *PlatformHubGcsStorageFeed:
		resource.DownloadAttempts = typedFeed.DownloadAttempts
		resource.DownloadRetryBackoffSeconds = typedFeed.DownloadRetryBackoffSeconds
		resource.OidcAuthentication = fromGoogleOidcAuthentication(typedFeed.OidcAuthentication)
		resource.Project = typedFeed.Project
		resource.ServiceAccountJsonKey = typedFeed.ServiceAccountJsonKey
		resource.UseServiceAccountKey = typedFeed.UseServiceAccountKey
	case *PlatformHubGitHubFeed:
		resource.DownloadAttempts = typedFeed.DownloadAttempts
		resource.DownloadRetryBackoffSeconds = typedFeed.DownloadRetryBackoffSeconds
		resource.FeedURI = typedFeed.FeedURI
		resource.Password = typedFeed.Password
		resource.Username = typedFeed.Username
	case *PlatformHubGoogleContainerRegistryFeed:
		resource.copyFromDockerFeed(&typedFeed.PlatformHubDockerFeed)
		resource.OidcAuthentication = fromGoogleOidcAuthentication(typedFeed.OidcAuthentication)
	case *PlatformHubHelmFeed:
		resource.FeedURI = typedFeed.FeedURI
		resource.Password = typedFeed.Password
		resource.Username = typedFeed.Username
	case *PlatformHubMavenFeed:
		resource.DownloadAttempts = typedFeed.DownloadAttempts
		resource.DownloadRetryBackoffSeconds = typedFeed.DownloadRetryBackoffSeconds
		resource.FeedURI = typedFeed.FeedURI
		resource.Password = typedFeed.Password
		resource.Username = typedFeed.Username
	case *PlatformHubNpmFeed:
		resource.DownloadAttempts = typedFeed.DownloadAttempts
		resource.DownloadRetryBackoffSeconds = typedFeed.DownloadRetryBackoffSeconds
		resource.FeedURI = typedFeed.FeedURI
		resource.Password = typedFeed.Password
		resource.Username = typedFeed.Username
	case *PlatformHubNuGetFeed:
		resource.DownloadAttempts = typedFeed.DownloadAttempts
		resource.DownloadRetryBackoffSeconds = typedFeed.DownloadRetryBackoffSeconds
		resource.EnhancedMode = typedFeed.EnhancedMode
		resource.FeedURI = typedFeed.FeedURI
		resource.Password = typedFeed.Password
		resource.Username = typedFeed.Username
	case *PlatformHubOciRegistryFeed:
		resource.FeedURI = typedFeed.FeedURI
		resource.Password = typedFeed.Password
		resource.Username = typedFeed.Username
	case *PlatformHubPyPiFeed:
		resource.DownloadAttempts = typedFeed.DownloadAttempts
		resource.DownloadRetryBackoffSeconds = typedFeed.DownloadRetryBackoffSeconds
		resource.FeedURI = typedFeed.FeedURI
		resource.Password = typedFeed.Password
		resource.Username = typedFeed.Username
	case *PlatformHubS3Feed:
		resource.AccessKey = typedFeed.AccessKey
		resource.Endpoint = typedFeed.Endpoint
		resource.Region = typedFeed.Region
		resource.SecretKey = typedFeed.SecretKey
		resource.UseMachineCredentials = typedFeed.UseMachineCredentials
	default:
		return nil, internal.CreateInvalidParameterError("ToPlatformHubFeedResource", "FeedType")
	}

	resource.SetSlug(feed.GetSlug())
	resource.SetPackageAcquisitionLocationOptions(feed.GetPackageAcquisitionLocationOptions())
	resource.SetID(feed.GetID())
	resource.SetLinks(feed.GetLinks())
	resource.SetModifiedBy(feed.GetModifiedBy())
	resource.SetModifiedOn(feed.GetModifiedOn())

	return resource, nil
}

var _ IPlatformHubFeed = &PlatformHubFeedResource{}
