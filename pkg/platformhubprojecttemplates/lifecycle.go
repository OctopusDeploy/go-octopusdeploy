package platformhubprojecttemplates

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/resources"
)

const (
	lifecyclesTemplate        = "/api/platformhub/{gitRef}/projecttemplates/{templateSlug}/lifecycles{/lifecycleSlug}{?partialName,skip,take}"
	lifecyclePreviewsTemplate = "/api/platformhub/{gitRef}/projecttemplates/{templateSlug}/lifecycles/previews{?partialName,skip,take}"
	deleteLifecycleTemplate   = "/api/platformhub/{gitRef}/projecttemplates/{templateSlug}/lifecycles/{lifecycleSlug}{?changeDescription}"
)

// Lifecycle is a lifecycle defined in a project template. Projects created
// from a template that manages channels and lifecycles get its lifecycles.
// Unlike a space lifecycle, its phases list the names of template parameters
// that hold environments rather than environment IDs. The server only serves
// template lifecycles when the project-template-lifecycles feature toggle is
// on.
type Lifecycle struct {
	ProjectTemplateSlug string `json:"ProjectTemplateSlug"`
	GitRef              string `json:"GitRef"`
	Name                string `json:"Name"`
	// Slug is generated from the name when it's empty on create.
	Slug        string `json:"Slug,omitempty"`
	Description string `json:"Description,omitempty"`
	// ReleaseRetentionPolicy and TentacleRetentionPolicy default to keeping
	// everything when nil on create.
	ReleaseRetentionPolicy  *core.RetentionPeriod `json:"ReleaseRetentionPolicy,omitempty"`
	TentacleRetentionPolicy *core.RetentionPeriod `json:"TentacleRetentionPolicy,omitempty"`
	Phases                  []*Phase              `json:"Phases"`
}

// Phase is a phase of a project template lifecycle.
type Phase struct {
	Name string `json:"Name"`
	// AutomaticEnvironments and ManualEnvironments are names of template
	// parameters whose values are environments.
	AutomaticEnvironments              []string              `json:"AutomaticEnvironments"`
	ManualEnvironments                 []string              `json:"ManualEnvironments"`
	MinimumEnvironmentsBeforePromotion int32                 `json:"MinimumEnvironmentsBeforePromotion"`
	IsOptionalPhase                    bool                  `json:"IsOptionalPhase"`
	IsPriorityPhase                    bool                  `json:"IsPriorityPhase"`
	ReleaseRetentionPolicy             *core.RetentionPeriod `json:"ReleaseRetentionPolicy,omitempty"`
	TentacleRetentionPolicy            *core.RetentionPeriod `json:"TentacleRetentionPolicy,omitempty"`
}

// LifecyclesQuery represents the query parameters for listing project template lifecycles.
type LifecyclesQuery struct {
	GitRef       string
	TemplateSlug string
	PartialName  string
	Skip         int
	Take         int
}

type createLifecycleCommand struct {
	GitRef                  string                `json:"GitRef"`
	TemplateSlug            string                `json:"TemplateSlug"`
	Name                    string                `json:"Name"`
	Slug                    string                `json:"Slug,omitempty"`
	Description             string                `json:"Description,omitempty"`
	ReleaseRetentionPolicy  *core.RetentionPeriod `json:"ReleaseRetentionPolicy,omitempty"`
	TentacleRetentionPolicy *core.RetentionPeriod `json:"TentacleRetentionPolicy,omitempty"`
	Phases                  []*Phase              `json:"Phases"`
	ChangeDescription       string                `json:"ChangeDescription,omitempty"`
}

type modifyLifecycleCommand struct {
	GitRef                  string                `json:"GitRef"`
	TemplateSlug            string                `json:"TemplateSlug"`
	LifecycleSlug           string                `json:"LifecycleSlug"`
	Name                    string                `json:"Name"`
	Description             string                `json:"Description,omitempty"`
	ReleaseRetentionPolicy  *core.RetentionPeriod `json:"ReleaseRetentionPolicy,omitempty"`
	TentacleRetentionPolicy *core.RetentionPeriod `json:"TentacleRetentionPolicy,omitempty"`
	Phases                  []*Phase              `json:"Phases"`
	ChangeDescription       string                `json:"ChangeDescription,omitempty"`
}

// ListLifecycles returns a page of the lifecycles of a project template at a Git reference.
func ListLifecycles(client newclient.Client, query LifecyclesQuery) (*resources.Resources[*Lifecycle], error) {
	return listLifecycles(client, lifecyclesTemplate, query)
}

// ListLifecyclePreviews returns a page of the lifecycles of a project template
// as projects will see them. A lifecycle without phases gets a phase for each
// template parameter whose values are environments.
func ListLifecyclePreviews(client newclient.Client, query LifecyclesQuery) (*resources.Resources[*Lifecycle], error) {
	return listLifecycles(client, lifecyclePreviewsTemplate, query)
}

// GetLifecycle returns the project template lifecycle with the given slug.
func GetLifecycle(client newclient.Client, gitRef string, templateSlug string, lifecycleSlug string) (*Lifecycle, error) {
	if err := validateChildReference(gitRef, templateSlug, "lifecycleSlug", lifecycleSlug); err != nil {
		return nil, err
	}

	path, err := client.URITemplateCache().Expand(lifecyclesTemplate, map[string]any{"gitRef": gitRef, "templateSlug": templateSlug, "lifecycleSlug": lifecycleSlug})
	if err != nil {
		return nil, err
	}

	return newclient.Get[Lifecycle](client.HttpSession(), path)
}

// AddLifecycle creates a lifecycle in the project template and Git reference
// that the lifecycle names, and commits it with the given message.
func AddLifecycle(client newclient.Client, lifecycle *Lifecycle, commitMessage string) (*Lifecycle, error) {
	if err := validateLifecycle(lifecycle, false); err != nil {
		return nil, err
	}

	path, err := client.URITemplateCache().Expand(lifecyclesTemplate, map[string]any{"gitRef": lifecycle.GitRef, "templateSlug": lifecycle.ProjectTemplateSlug})
	if err != nil {
		return nil, err
	}

	command := createLifecycleCommand{
		GitRef:                  lifecycle.GitRef,
		TemplateSlug:            lifecycle.ProjectTemplateSlug,
		Name:                    lifecycle.Name,
		Slug:                    lifecycle.Slug,
		Description:             lifecycle.Description,
		ReleaseRetentionPolicy:  lifecycle.ReleaseRetentionPolicy,
		TentacleRetentionPolicy: lifecycle.TentacleRetentionPolicy,
		Phases:                  newPhases(lifecycle.Phases),
		ChangeDescription:       commitMessage,
	}

	return newclient.Post[Lifecycle](client.HttpSession(), path, command)
}

// UpdateLifecycle replaces a project template lifecycle and commits the change
// with the given message.
func UpdateLifecycle(client newclient.Client, lifecycle *Lifecycle, commitMessage string) (*Lifecycle, error) {
	if err := validateLifecycle(lifecycle, true); err != nil {
		return nil, err
	}

	path, err := client.URITemplateCache().Expand(lifecyclesTemplate, map[string]any{"gitRef": lifecycle.GitRef, "templateSlug": lifecycle.ProjectTemplateSlug, "lifecycleSlug": lifecycle.Slug})
	if err != nil {
		return nil, err
	}

	command := modifyLifecycleCommand{
		GitRef:                  lifecycle.GitRef,
		TemplateSlug:            lifecycle.ProjectTemplateSlug,
		LifecycleSlug:           lifecycle.Slug,
		Name:                    lifecycle.Name,
		Description:             lifecycle.Description,
		ReleaseRetentionPolicy:  lifecycle.ReleaseRetentionPolicy,
		TentacleRetentionPolicy: lifecycle.TentacleRetentionPolicy,
		Phases:                  newPhases(lifecycle.Phases),
		ChangeDescription:       commitMessage,
	}

	return newclient.Put[Lifecycle](client.HttpSession(), path, command)
}

// DeleteLifecycle deletes a project template lifecycle and commits the change
// with the given message.
func DeleteLifecycle(client newclient.Client, gitRef string, templateSlug string, lifecycleSlug string, commitMessage string) error {
	if err := validateChildReference(gitRef, templateSlug, "lifecycleSlug", lifecycleSlug); err != nil {
		return err
	}

	path, err := client.URITemplateCache().Expand(deleteLifecycleTemplate, deleteParameters(gitRef, templateSlug, "lifecycleSlug", lifecycleSlug, commitMessage))
	if err != nil {
		return err
	}

	return newclient.Delete(client.HttpSession(), path)
}

func listLifecycles(client newclient.Client, uriTemplate string, query LifecyclesQuery) (*resources.Resources[*Lifecycle], error) {
	if internal.IsEmpty(query.GitRef) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("GitRef")
	}
	if internal.IsEmpty(query.TemplateSlug) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("TemplateSlug")
	}

	path, err := client.URITemplateCache().Expand(uriTemplate, listParameters(query.GitRef, query.TemplateSlug, query.PartialName, query.Skip, query.Take))
	if err != nil {
		return nil, err
	}

	return newclient.Get[resources.Resources[*Lifecycle]](client.HttpSession(), path)
}

func validateLifecycle(lifecycle *Lifecycle, requireSlug bool) error {
	if lifecycle == nil {
		return internal.CreateRequiredParameterIsEmptyOrNilError("lifecycle")
	}
	if internal.IsEmpty(lifecycle.GitRef) {
		return internal.CreateRequiredParameterIsEmptyOrNilError("GitRef")
	}
	if internal.IsEmpty(lifecycle.ProjectTemplateSlug) {
		return internal.CreateRequiredParameterIsEmptyOrNilError("ProjectTemplateSlug")
	}
	if requireSlug && internal.IsEmpty(lifecycle.Slug) {
		return internal.CreateRequiredParameterIsEmptyOrNilError("Slug")
	}
	if internal.IsEmpty(lifecycle.Name) {
		return internal.CreateRequiredParameterIsEmptyOrNilError("Name")
	}
	return nil
}

// newPhases copies phases, sending empty environment lists rather than null.
func newPhases(phases []*Phase) []*Phase {
	result := make([]*Phase, 0, len(phases))
	for _, phase := range phases {
		if phase == nil {
			continue
		}
		copied := *phase
		copied.AutomaticEnvironments = emptyIfNil(phase.AutomaticEnvironments)
		copied.ManualEnvironments = emptyIfNil(phase.ManualEnvironments)
		result = append(result, &copied)
	}
	return result
}
