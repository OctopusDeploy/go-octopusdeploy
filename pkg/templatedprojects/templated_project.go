package templatedprojects

import (
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprocesstemplates"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprojecttemplates"
)

// Parameter value types.
const (
	ParameterValueTypeString    = "String"
	ParameterValueTypeSensitive = "Sensitive"
	ParameterValueTypePackage   = "Package"
	ParameterValueTypeProject   = "Project"
)

// TemplateSummary describes the project template version a project was
// created from.
type TemplateSummary struct {
	// ID is the project template's identifier at its Git reference.
	ID          string                            `json:"Id"`
	Name        string                            `json:"Name"`
	GitRef      string                            `json:"GitRef"`
	Slug        string                            `json:"Slug"`
	Description string                            `json:"Description,omitempty"`
	Icon        *platformhubprocesstemplates.Icon `json:"Icon,omitempty"`
	// Version is the published version the project uses.
	Version string `json:"Version"`
}

// ParameterValue is the value a project gives a project template parameter.
// Type says which fields are used: Value for ParameterValueTypeString,
// ParameterValueTypeProject and ParameterValueTypeSensitive, and PackageID,
// Feed and Version for ParameterValueTypePackage. A parameter whose values
// are a list, for example environments, takes them as a comma-separated
// string.
type ParameterValue struct {
	Name string `json:"Name"`
	Type string `json:"Type"`
	// Value is sent as a plain string, or as a sensitive value when created
	// with core.NewPropertyValue(value, true). The server doesn't return
	// sensitive values.
	Value *core.PropertyValue `json:"Value,omitempty"`
	// PackageID is the ID of the package for a package parameter.
	PackageID string `json:"PackageId,omitempty"`
	// Feed is the ID or name of the feed for a package parameter.
	Feed string `json:"Feed,omitempty"`
	// Version is an optional package version for a package parameter.
	Version string `json:"Version,omitempty"`
}

// NewParameterValue returns a string parameter value.
func NewParameterValue(name string, value string) *ParameterValue {
	propertyValue := core.NewPropertyValue(value, false)
	return &ParameterValue{Name: name, Type: ParameterValueTypeString, Value: &propertyValue}
}

// NewSensitiveParameterValue returns a sensitive parameter value.
func NewSensitiveParameterValue(name string, value string) *ParameterValue {
	propertyValue := core.NewPropertyValue(value, true)
	return &ParameterValue{Name: name, Type: ParameterValueTypeSensitive, Value: &propertyValue}
}

// NewPackageParameterValue returns a package parameter value. The version is optional.
func NewPackageParameterValue(name string, packageID string, feed string, version string) *ParameterValue {
	return &ParameterValue{Name: name, Type: ParameterValueTypePackage, PackageID: packageID, Feed: feed, Version: version}
}

// Parameters are the parameters of the project template version a project
// uses, and the values the project gives them.
type Parameters struct {
	Parameters      []*platformhubprojecttemplates.Parameter `json:"Parameters"`
	ParameterValues []*ParameterValue                        `json:"ParameterValues"`
}

// ValuesStatus says whether a project's parameter values are valid for the
// project template version it uses.
type ValuesStatus struct {
	HasValidTemplateValues bool `json:"HasValidTemplateValues"`
}

// AvailableProjectTemplate is a project template that is published and shared
// with a space, so projects in the space can be created from it.
type AvailableProjectTemplate struct {
	Slug                    string                            `json:"Slug"`
	Name                    string                            `json:"Name"`
	Description             string                            `json:"Description,omitempty"`
	Icon                    *platformhubprocesstemplates.Icon `json:"Icon,omitempty"`
	LatestVersion           *AvailableVersion                 `json:"LatestVersion,omitempty"`
	LatestPreReleaseVersion *AvailableVersion                 `json:"LatestPreReleaseVersion,omitempty"`
}

// AvailableVersion is a published version of a project template.
type AvailableVersion struct {
	Version       string     `json:"Version"`
	PublishedDate *time.Time `json:"PublishedDate,omitempty"`
	// Persistence is "Octopus" or "Git".
	Persistence string `json:"Persistence"`
}

// AvailableProjectTemplatesQuery represents the query parameters for listing
// the project templates available to a space. An empty SpaceID uses the
// client's space.
type AvailableProjectTemplatesQuery struct {
	SpaceID     string
	PartialName string
	Skip        int
	Take        int
}

// AvailableProjectTemplatesQueryResult is a page of the project templates
// available to a space.
type AvailableProjectTemplatesQueryResult struct {
	ProjectTemplates []*AvailableProjectTemplate `json:"ProjectTemplates"`
	TotalResults     int                         `json:"TotalResults"`
	ItemsPerPage     int                         `json:"ItemsPerPage"`
}

// VersionSummary is the latest versions of a project template available to a space.
type VersionSummary struct {
	ProjectTemplateSlug     string `json:"ProjectTemplateSlug"`
	LatestPreReleaseVersion string `json:"LatestPreReleaseVersion,omitempty"`
	LatestStableVersion     string `json:"LatestStableVersion,omitempty"`
	IsOnlyPreRelease        bool   `json:"IsOnlyPreRelease"`
}
