package platformhubfeeds

import (
	"github.com/go-playground/validator/v10"
	"github.com/go-playground/validator/v10/non-standard/validators"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/resources"
)

// IPlatformHubFeed defines the interface for Platform Hub feeds.
type IPlatformHubFeed interface {
	GetFeedType() feeds.FeedType
	GetPackageAcquisitionLocationOptions() []string
	GetSlug() string
	SetPackageAcquisitionLocationOptions([]string)
	SetSlug(string)

	resources.IHasName
	resources.IResource
}

// platformHubFeed is the embedded struct used for all Platform Hub feeds.
type platformHubFeed struct {
	FeedType feeds.FeedType `json:"FeedType" validate:"required,notblank"`
	Name     string         `json:"Name" validate:"required,notblank"`
	Slug     string         `json:"Slug,omitempty"`

	// PackageAcquisitionLocationOptions is set by the server based on the feed
	// type. The server ignores it when a feed is created or modified.
	PackageAcquisitionLocationOptions []string `json:"PackageAcquisitionLocationOptions,omitempty"`

	resources.Resource
}

// newPlatformHubFeed creates and initializes a Platform Hub feed.
func newPlatformHubFeed(name string, feedType feeds.FeedType) *platformHubFeed {
	return &platformHubFeed{
		FeedType: feedType,
		Name:     name,
		Resource: *resources.NewResource(),
	}
}

// GetFeedType returns the type of this feed.
func (f *platformHubFeed) GetFeedType() feeds.FeedType {
	return f.FeedType
}

// GetName returns the name of the feed.
func (f *platformHubFeed) GetName() string {
	return f.Name
}

// GetPackageAcquisitionLocationOptions returns the package acquisition location options of the feed.
func (f *platformHubFeed) GetPackageAcquisitionLocationOptions() []string {
	return f.PackageAcquisitionLocationOptions
}

// GetSlug returns the slug of the feed.
func (f *platformHubFeed) GetSlug() string {
	return f.Slug
}

// SetName sets the name of the feed.
func (f *platformHubFeed) SetName(name string) {
	f.Name = name
}

// SetPackageAcquisitionLocationOptions sets the package acquisition location options of the feed.
func (f *platformHubFeed) SetPackageAcquisitionLocationOptions(packageAcquisitionLocationOptions []string) {
	f.PackageAcquisitionLocationOptions = packageAcquisitionLocationOptions
}

// SetSlug sets the slug of the feed.
func (f *platformHubFeed) SetSlug(slug string) {
	f.Slug = slug
}

// Validate checks the state of the feed and returns an error if invalid.
func (f *platformHubFeed) Validate() error {
	return validate(f)
}

// validate runs the struct validator with the custom validations used by Platform Hub feeds.
func validate(feed any) error {
	v := validator.New()
	err := v.RegisterValidation("notblank", validators.NotBlank)
	if err != nil {
		return err
	}
	return v.Struct(feed)
}

var _ IPlatformHubFeed = &platformHubFeed{}
