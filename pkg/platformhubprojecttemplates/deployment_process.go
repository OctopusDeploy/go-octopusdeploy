package platformhubprojecttemplates

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprocesstemplates"
)

const (
	deploymentProcessTemplate         = "/api/platformhub/{gitRef}/projecttemplates/{slug}/deploymentprocess"
	resolvedDeploymentProcessTemplate = "/api/platformhub/{gitRef}/projecttemplates/{slug}/deploymentprocess/resolved"
)

// Process element types in a project template deployment process.
const (
	ProcessElementTypeStep = "Step"
	// ProcessElementTypeSlot is a placeholder that projects created from the
	// template fill with their own steps. The server only accepts slots when
	// the flexible-project-templates feature toggle is on.
	ProcessElementTypeSlot = "Slot"
)

// ProcessElement is a step or a slot in a project template deployment
// process. Type says which it is. A step uses the embedded step fields, and a
// slot only uses Type, Name, Slug and Description. The server returns a
// slot's slug as its ID.
type ProcessElement struct {
	Type string `json:"Type,omitempty"`
	// Description is the description of a slot. Steps don't have one.
	Description string `json:"Description,omitempty"`

	platformhubprocesstemplates.Step
}

// NewStepElement returns a process element for a deployment step.
func NewStepElement(step *platformhubprocesstemplates.Step) *ProcessElement {
	element := &ProcessElement{Type: ProcessElementTypeStep}
	if step != nil {
		element.Step = *step
	}
	return element
}

// NewSlotElement returns a process element for a slot.
func NewSlotElement(name string, slug string, description string) *ProcessElement {
	element := &ProcessElement{Type: ProcessElementTypeSlot, Description: description}
	element.Name = name
	element.Slug = slug
	return element
}

// IsSlot reports whether the process element is a slot.
func (e *ProcessElement) IsSlot() bool {
	return e.Type == ProcessElementTypeSlot
}

// DeploymentProcess is the deployment process of a project template. Its
// steps are the same as a project's deployment steps, and it can also hold
// slots.
type DeploymentProcess struct {
	// ID is the template slug. It is read only.
	ID                  string            `json:"Id,omitempty"`
	ProjectTemplateSlug string            `json:"ProjectTemplateSlug"`
	GitRef              string            `json:"GitRef"`
	Steps               []*ProcessElement `json:"Steps"`
}

type modifyDeploymentProcessCommand struct {
	Slug              string            `json:"Slug"`
	GitRef            string            `json:"GitRef"`
	Steps             []*ProcessElement `json:"Steps"`
	ChangeDescription string            `json:"ChangeDescription,omitempty"`
}

// GetDeploymentProcess returns the deployment process of a project template at
// a Git reference.
func GetDeploymentProcess(client newclient.Client, gitRef string, slug string) (*DeploymentProcess, error) {
	return getDeploymentProcess(client, deploymentProcessTemplate, gitRef, slug)
}

// GetResolvedDeploymentProcess returns the deployment process of a project
// template at a Git reference with the steps of any process templates it uses
// expanded. The server leaves slots out of the resolved process.
func GetResolvedDeploymentProcess(client newclient.Client, gitRef string, slug string) (*DeploymentProcess, error) {
	return getDeploymentProcess(client, resolvedDeploymentProcessTemplate, gitRef, slug)
}

// UpdateDeploymentProcess replaces the steps and slots of a project template
// deployment process and commits the change with the given message.
func UpdateDeploymentProcess(client newclient.Client, deploymentProcess *DeploymentProcess, commitMessage string) (*DeploymentProcess, error) {
	if deploymentProcess == nil {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("deploymentProcess")
	}
	if internal.IsEmpty(deploymentProcess.GitRef) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("GitRef")
	}
	if internal.IsEmpty(deploymentProcess.ProjectTemplateSlug) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("ProjectTemplateSlug")
	}

	path, err := client.URITemplateCache().Expand(deploymentProcessTemplate, map[string]any{"gitRef": deploymentProcess.GitRef, "slug": deploymentProcess.ProjectTemplateSlug})
	if err != nil {
		return nil, err
	}

	command := modifyDeploymentProcessCommand{
		Slug:              deploymentProcess.ProjectTemplateSlug,
		GitRef:            deploymentProcess.GitRef,
		Steps:             emptyIfNil(deploymentProcess.Steps),
		ChangeDescription: commitMessage,
	}

	return newclient.Put[DeploymentProcess](client.HttpSession(), path, command)
}

func getDeploymentProcess(client newclient.Client, uriTemplate string, gitRef string, slug string) (*DeploymentProcess, error) {
	if internal.IsEmpty(gitRef) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("gitRef")
	}
	if internal.IsEmpty(slug) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("slug")
	}

	path, err := client.URITemplateCache().Expand(uriTemplate, map[string]any{"gitRef": gitRef, "slug": slug})
	if err != nil {
		return nil, err
	}

	return newclient.Get[DeploymentProcess](client.HttpSession(), path)
}

// emptyIfNil returns an empty slice for nil, because the server treats a null
// list differently from an empty one.
func emptyIfNil[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}
