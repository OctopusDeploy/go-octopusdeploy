package platformhubprojecttemplates

import (
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprocesstemplates"
)

// ManagedTemplateResourceChannelsAndLifecycles means the project template
// manages the channels and lifecycles of projects created from it.
const ManagedTemplateResourceChannelsAndLifecycles = "ChannelsAndLifecycles"

// ProjectTemplate is a project template stored in Platform Hub Git.
type ProjectTemplate struct {
	// ID is the server's identifier for the template at its Git reference. It is read only.
	ID                     string                            `json:"Id,omitempty"`
	GitRef                 string                            `json:"GitRef"`
	Slug                   string                            `json:"Slug"`
	Name                   string                            `json:"Name"`
	Description            string                            `json:"Description,omitempty"`
	Icon                   *platformhubprocesstemplates.Icon `json:"Icon,omitempty"`
	TenantedDeploymentMode core.TenantedDeploymentMode       `json:"TenantedDeploymentMode,omitempty"`
	// ManagedTemplateResources lists what the template manages for its
	// projects, for example ManagedTemplateResourceChannelsAndLifecycles.
	ManagedTemplateResources []string `json:"ManagedTemplateResources"`
	// Persistence is "Octopus" or "Git".
	Persistence string `json:"Persistence,omitempty"`
	// Lifecycle is the slug of the template lifecycle projects use by default.
	Lifecycle string `json:"Lifecycle,omitempty"`
}

// ProjectTemplateSummary is a project template as it appears in a list.
type ProjectTemplateSummary struct {
	ID          string                            `json:"Id"`
	Name        string                            `json:"Name"`
	GitRef      string                            `json:"GitRef"`
	Slug        string                            `json:"Slug"`
	Description string                            `json:"Description,omitempty"`
	Icon        *platformhubprocesstemplates.Icon `json:"Icon,omitempty"`
	// Version is the latest published version, empty when none is published.
	Version          string     `json:"Version,omitempty"`
	PublishedDate    *time.Time `json:"PublishedDate,omitempty"`
	Usages           []*Usage   `json:"Usages"`
	IsShared         bool       `json:"IsShared"`
	IsMissingFromGit bool       `json:"IsMissingFromGit"`
}

// Usage is a project created from a project template.
type Usage struct {
	Space   *UsageSpace   `json:"Space"`
	Project *UsageProject `json:"Project"`
	Version string        `json:"Version,omitempty"`
}

// UsageSpace is the space of a project created from a project template.
type UsageSpace struct {
	ID   string                            `json:"Id"`
	Name string                            `json:"Name"`
	Icon *platformhubprocesstemplates.Icon `json:"Icon,omitempty"`
}

// UsageProject is a project created from a project template.
type UsageProject struct {
	ID   string                            `json:"Id"`
	Name string                            `json:"Name"`
	Slug string                            `json:"Slug"`
	Icon *platformhubprocesstemplates.Icon `json:"Icon,omitempty"`
}

// Slot is a placeholder in a project template's deployment process that
// projects fill with their own steps.
type Slot struct {
	ID          string `json:"Id"`
	Name        string `json:"Name"`
	Slug        string `json:"Slug"`
	Description string `json:"Description,omitempty"`
}

// ProjectTemplateVersion is a published version of a project template.
type ProjectTemplateVersion struct {
	ID                       string                              `json:"Id"`
	Name                     string                              `json:"Name"`
	Slug                     string                              `json:"Slug"`
	Description              string                              `json:"Description,omitempty"`
	GitRef                   string                              `json:"GitRef"`
	GitCommit                string                              `json:"GitCommit"`
	Version                  string                              `json:"Version"`
	PublishedDate            time.Time                           `json:"PublishedDate"`
	ReleaseNotes             string                              `json:"ReleaseNotes,omitempty"`
	IsPreRelease             bool                                `json:"IsPreRelease"`
	Icon                     *platformhubprocesstemplates.Icon   `json:"Icon,omitempty"`
	TenantedDeploymentMode   core.TenantedDeploymentMode         `json:"TenantedDeploymentMode"`
	Persistence              string                              `json:"Persistence"`
	ManagedTemplateResources []string                            `json:"ManagedTemplateResources"`
	Steps                    []*platformhubprocesstemplates.Step `json:"Steps"`
	Slots                    []*Slot                             `json:"Slots"`
}

// SharingConfiguration describes the spaces a project template is shared with.
type SharingConfiguration struct {
	IndividuallySharedSpaceIDs []string `json:"IndividuallySharedSpaceIds"`
	SharedToAllSpaces          bool     `json:"SharedToAllSpaces"`
}

// ShareResult is the server's response to sharing a project template.
type ShareResult struct {
	IndividuallySharedSpaceIDs   []string `json:"IndividuallySharedSpaceIds"`
	IndividuallyUnsharedSpaceIDs []string `json:"IndividuallyUnsharedSpaceIds"`
	SharedToAllSpaces            bool     `json:"SharedToAllSpaces"`
}
