package platformhubprocesstemplates

import (
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/deployments"
)

// Icon is the icon shown for a process template.
type Icon struct {
	// ID is the Font Awesome icon ID, for example "rocket".
	ID string `json:"Id"`
	// Color is the icon background colour as a hex string, for example "#3CA4F3".
	Color string `json:"Color"`
}

// Step is a deployment step in a process template. It adds the step slug,
// which the server stores in Platform Hub Git, to deployments.DeploymentStep.
type Step struct {
	Slug string `json:"Slug,omitempty"`

	deployments.DeploymentStep
}

// NewStep returns a step with the given name and the server's defaults.
func NewStep(name string) *Step {
	return &Step{DeploymentStep: *deployments.NewDeploymentStep(name)}
}

// Parameter is a parameter that projects using the process template provide a value for.
type Parameter struct {
	Name            string            `json:"Name"`
	Label           string            `json:"Label"`
	HelpText        string            `json:"HelpText"`
	IsOptional      bool              `json:"IsOptional"`
	DisplaySettings map[string]string `json:"DisplaySettings"`
	// Values are the default values of the parameter.
	Values []*ParameterValue `json:"Values"`
	// HasUnresolvedSensitiveDefault is true when the server can't find the
	// parameter's sensitive default value, so it must be set again or removed
	// before a version can be created. The server ignores it when sent.
	HasUnresolvedSensitiveDefault bool `json:"HasUnresolvedSensitiveDefault,omitempty"`
}

// ParameterValue is a default value of a parameter and the scope it applies to.
type ParameterValue struct {
	Value core.PropertyValue `json:"Value"`
	// Scope maps a scope field name, for example "Environment", to its values.
	Scope map[string][]string `json:"Scope"`
}

// ProcessTemplate is a process template stored in Platform Hub Git.
type ProcessTemplate struct {
	// ID is the server's identifier for the template at its Git reference. It is read only.
	ID          string       `json:"Id,omitempty"`
	GitRef      string       `json:"GitRef"`
	Slug        string       `json:"Slug"`
	Name        string       `json:"Name"`
	Description string       `json:"Description,omitempty"`
	Icon        *Icon        `json:"Icon,omitempty"`
	Steps       []*Step      `json:"Steps"`
	Parameters  []*Parameter `json:"Parameters"`
}

// ProcessTemplateVersion is a published version of a process template.
type ProcessTemplateVersion struct {
	ID            string       `json:"Id"`
	Name          string       `json:"Name"`
	Slug          string       `json:"Slug"`
	Description   string       `json:"Description,omitempty"`
	GitRef        string       `json:"GitRef"`
	GitCommit     string       `json:"GitCommit"`
	Version       string       `json:"Version"`
	Steps         []*Step      `json:"Steps"`
	Parameters    []*Parameter `json:"Parameters"`
	Icon          *Icon        `json:"Icon,omitempty"`
	PublishedDate time.Time    `json:"PublishedDate"`
	IsPreRelease  bool         `json:"IsPreRelease"`
}

// PublishedProcessTemplate is the process template published as the version
// that best matches a version mask.
type PublishedProcessTemplate struct {
	ProcessTemplate        *ProcessTemplate `json:"ProcessTemplate"`
	ProcessTemplateVersion string           `json:"ProcessTemplateVersion"`
}

// SharingConfiguration describes the spaces a process template is shared with.
type SharingConfiguration struct {
	IndividuallySharedSpaceIDs []string `json:"IndividuallySharedSpaceIds"`
	SharedToAllSpaces          bool     `json:"SharedToAllSpaces"`
}

// ShareResult is the server's response to sharing a process template.
type ShareResult struct {
	IndividuallySharedSpaceIDs   []string `json:"IndividuallySharedSpaceIds"`
	IndividuallyUnsharedSpaceIDs []string `json:"IndividuallyUnsharedSpaceIds"`
	SharedToAllSpaces            bool     `json:"SharedToAllSpaces"`
}
