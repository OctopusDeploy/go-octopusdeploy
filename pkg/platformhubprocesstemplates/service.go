package platformhubprocesstemplates

import (
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
)

const (
	template                 = "/api/platformhub/{gitRef}/processtemplates{/slug}{?skip,take}"
	deleteTemplate           = "/api/platformhub/{gitRef}/processtemplates/{slug}{?changeDescription,deleteAllVersions}"
	createVersionTemplate    = "/api/platformhub/{gitRef}/processtemplates/{slug}/versions"
	versionsTemplate         = "/api/platformhub/processtemplates/{slug}/versions{?skip,take,fromPublishedDate,toPublishedDate,versionMask}"
	publishedVersionTemplate = "/api/platformhub/processtemplates/{slug}/{versionMask}"
	sharingTemplate          = "/api/platformhub/processtemplates/{slug}/share"
	shareTemplate            = "/api/platformhub/{gitRef}/processtemplates/{slug}/share"
)

// ProcessTemplateDraft holds what is needed to create a process template. The
// server generates the slug from the name. Steps, parameters and an icon are
// set afterwards with Update.
type ProcessTemplateDraft struct {
	GitRef      string
	Name        string
	Description string
	// StarterTemplateID populates the new template from a built-in starter
	// template, for example "kubernetes" or "manual-approval-gate". When empty
	// the template is created without steps.
	StarterTemplateID string
}

// ProcessTemplatesQuery represents the query parameters for listing process templates.
type ProcessTemplatesQuery struct {
	GitRef string
	Skip   int
	Take   int
}

// ProcessTemplatesQueryResult is a page of process templates.
type ProcessTemplatesQueryResult struct {
	ProcessTemplates []*ProcessTemplate `json:"ProcessTemplates"`
	TotalResults     int                `json:"TotalResults"`
	ItemsPerPage     int                `json:"ItemsPerPage"`
}

// DeleteOptions are the optional settings for deleting a process template.
type DeleteOptions struct {
	// ChangeDescription is the Git commit message.
	ChangeDescription string
	// DeleteAllVersions also deletes versions published from other branches,
	// tags and commits. The server only allows it on the default branch.
	DeleteAllVersions bool
}

// VersionDraft holds what is needed to create a process template version.
type VersionDraft struct {
	GitRef string
	Slug   string
	// Version must be a semantic version.
	Version      string
	IsPreRelease bool
}

// VersionsQuery represents the query parameters for listing published versions of a process template.
type VersionsQuery struct {
	Slug              string
	Skip              int
	Take              int
	FromPublishedDate *time.Time
	ToPublishedDate   *time.Time
	VersionMask       string
}

// Share describes the spaces to share a process template with. Spaces that
// were shared before and aren't listed are unshared.
type Share struct {
	GitRef                     string
	Slug                       string
	IndividuallySharedSpaceIDs []string
	ShareToAllSpaces           bool
}

type createCommand struct {
	GitRef            string `json:"GitRef"`
	Name              string `json:"Name"`
	Description       string `json:"Description,omitempty"`
	ChangeDescription string `json:"ChangeDescription,omitempty"`
	StarterTemplateID string `json:"StarterTemplateId,omitempty"`
}

type modifyCommand struct {
	Slug              string       `json:"Slug"`
	GitRef            string       `json:"GitRef"`
	Name              string       `json:"Name"`
	Description       string       `json:"Description,omitempty"`
	Icon              *Icon        `json:"Icon,omitempty"`
	Steps             []*Step      `json:"Steps"`
	Parameters        []*Parameter `json:"Parameters"`
	ChangeDescription string       `json:"ChangeDescription,omitempty"`
}

type createVersionCommand struct {
	Slug         string `json:"Slug"`
	GitRef       string `json:"GitRef"`
	Version      string `json:"Version"`
	IsPreRelease bool   `json:"IsPreRelease"`
}

type shareCommand struct {
	Slug                       string   `json:"Slug"`
	GitRef                     string   `json:"GitRef"`
	IndividuallySharedSpaceIDs []string `json:"IndividuallySharedSpaceIds"`
	ShareToAllSpaces           bool     `json:"ShareToAllSpaces"`
}

// Add creates a process template in Platform Hub Git and commits it with the given message.
func Add(client newclient.Client, draft ProcessTemplateDraft, commitMessage string) (*ProcessTemplate, error) {
	if internal.IsEmpty(draft.GitRef) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("GitRef")
	}
	if internal.IsEmpty(draft.Name) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("Name")
	}

	path, err := client.URITemplateCache().Expand(template, map[string]any{"gitRef": draft.GitRef})
	if err != nil {
		return nil, err
	}

	command := createCommand{
		GitRef:            draft.GitRef,
		Name:              draft.Name,
		Description:       draft.Description,
		ChangeDescription: commitMessage,
		StarterTemplateID: draft.StarterTemplateID,
	}

	return newclient.Post[ProcessTemplate](client.HttpSession(), path, command)
}

// GetBySlug returns the process template with the given slug at the given Git reference.
func GetBySlug(client newclient.Client, gitRef string, slug string) (*ProcessTemplate, error) {
	if internal.IsEmpty(gitRef) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("gitRef")
	}
	if internal.IsEmpty(slug) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("slug")
	}

	path, err := client.URITemplateCache().Expand(template, map[string]any{"gitRef": gitRef, "slug": slug})
	if err != nil {
		return nil, err
	}

	return newclient.Get[ProcessTemplate](client.HttpSession(), path)
}

// List returns a page of the process templates at a Git reference, sorted by name.
func List(client newclient.Client, query ProcessTemplatesQuery) (*ProcessTemplatesQueryResult, error) {
	if internal.IsEmpty(query.GitRef) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("GitRef")
	}

	parameters := map[string]any{"gitRef": query.GitRef}
	if query.Skip > 0 {
		parameters["skip"] = query.Skip
	}
	if query.Take > 0 {
		parameters["take"] = query.Take
	}

	path, err := client.URITemplateCache().Expand(template, parameters)
	if err != nil {
		return nil, err
	}

	return newclient.Get[ProcessTemplatesQueryResult](client.HttpSession(), path)
}

// Update replaces the name, description, icon, steps and parameters of a
// process template and commits the change with the given message. An empty
// description or a nil icon clears it. Steps that run on a worker must set
// WorkerPoolVariable to the name of a worker pool parameter.
func Update(client newclient.Client, processTemplate *ProcessTemplate, commitMessage string) (*ProcessTemplate, error) {
	if processTemplate == nil {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("processTemplate")
	}
	if internal.IsEmpty(processTemplate.GitRef) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("GitRef")
	}
	if internal.IsEmpty(processTemplate.Slug) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("Slug")
	}
	if internal.IsEmpty(processTemplate.Name) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("Name")
	}

	path, err := client.URITemplateCache().Expand(template, map[string]any{"gitRef": processTemplate.GitRef, "slug": processTemplate.Slug})
	if err != nil {
		return nil, err
	}

	return newclient.Put[ProcessTemplate](client.HttpSession(), path, newModifyCommand(processTemplate, commitMessage))
}

// Delete deletes a process template from a Git branch or tag.
func Delete(client newclient.Client, gitRef string, slug string, options DeleteOptions) error {
	if internal.IsEmpty(gitRef) {
		return internal.CreateRequiredParameterIsEmptyOrNilError("gitRef")
	}
	if internal.IsEmpty(slug) {
		return internal.CreateRequiredParameterIsEmptyOrNilError("slug")
	}

	parameters := map[string]any{"gitRef": gitRef, "slug": slug}
	if options.ChangeDescription != "" {
		parameters["changeDescription"] = options.ChangeDescription
	}
	if options.DeleteAllVersions {
		parameters["deleteAllVersions"] = true
	}

	path, err := client.URITemplateCache().Expand(deleteTemplate, parameters)
	if err != nil {
		return err
	}

	return newclient.Delete(client.HttpSession(), path)
}

// CreateVersion publishes the process template at a Git reference as a new version.
func CreateVersion(client newclient.Client, draft VersionDraft) (*ProcessTemplateVersion, error) {
	if internal.IsEmpty(draft.GitRef) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("GitRef")
	}
	if internal.IsEmpty(draft.Slug) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("Slug")
	}
	if internal.IsEmpty(draft.Version) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("Version")
	}

	path, err := client.URITemplateCache().Expand(createVersionTemplate, map[string]any{"gitRef": draft.GitRef, "slug": draft.Slug})
	if err != nil {
		return nil, err
	}

	command := createVersionCommand{
		Slug:         draft.Slug,
		GitRef:       draft.GitRef,
		Version:      draft.Version,
		IsPreRelease: draft.IsPreRelease,
	}

	return newclient.Post[ProcessTemplateVersion](client.HttpSession(), path, command)
}

// ListVersions returns the published versions of a process template.
func ListVersions(client newclient.Client, query VersionsQuery) ([]*ProcessTemplateVersion, error) {
	if internal.IsEmpty(query.Slug) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("Slug")
	}

	parameters := map[string]any{"slug": query.Slug}
	if query.Skip > 0 {
		parameters["skip"] = query.Skip
	}
	if query.Take > 0 {
		parameters["take"] = query.Take
	}
	if query.FromPublishedDate != nil {
		parameters["fromPublishedDate"] = formatPublishedDate(*query.FromPublishedDate)
	}
	if query.ToPublishedDate != nil {
		parameters["toPublishedDate"] = formatPublishedDate(*query.ToPublishedDate)
	}
	if query.VersionMask != "" {
		parameters["versionMask"] = query.VersionMask
	}

	path, err := client.URITemplateCache().Expand(versionsTemplate, parameters)
	if err != nil {
		return nil, err
	}

	versions, err := newclient.Get[[]*ProcessTemplateVersion](client.HttpSession(), path)
	if err != nil {
		return nil, err
	}

	return *versions, nil
}

// GetPublishedVersion returns the published process template whose version
// best matches the version mask, for example "1.2.3", "1.2.X" or "1.X".
func GetPublishedVersion(client newclient.Client, slug string, versionMask string) (*PublishedProcessTemplate, error) {
	if internal.IsEmpty(slug) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("slug")
	}
	if internal.IsEmpty(versionMask) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("versionMask")
	}

	path, err := client.URITemplateCache().Expand(publishedVersionTemplate, map[string]any{"slug": slug, "versionMask": versionMask})
	if err != nil {
		return nil, err
	}

	return newclient.Get[PublishedProcessTemplate](client.HttpSession(), path)
}

// GetSharingConfiguration returns the spaces a process template is shared with.
func GetSharingConfiguration(client newclient.Client, slug string) (*SharingConfiguration, error) {
	if internal.IsEmpty(slug) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("slug")
	}

	path, err := client.URITemplateCache().Expand(sharingTemplate, map[string]any{"slug": slug})
	if err != nil {
		return nil, err
	}

	return newclient.Get[SharingConfiguration](client.HttpSession(), path)
}

// ShareWithSpaces sets the spaces a process template is shared with. The
// template must exist at the Git reference or have published versions.
func ShareWithSpaces(client newclient.Client, share Share) (*ShareResult, error) {
	if internal.IsEmpty(share.GitRef) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("GitRef")
	}
	if internal.IsEmpty(share.Slug) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("Slug")
	}

	path, err := client.URITemplateCache().Expand(shareTemplate, map[string]any{"gitRef": share.GitRef, "slug": share.Slug})
	if err != nil {
		return nil, err
	}

	spaceIDs := share.IndividuallySharedSpaceIDs
	if spaceIDs == nil {
		spaceIDs = []string{}
	}

	command := shareCommand{
		Slug:                       share.Slug,
		GitRef:                     share.GitRef,
		IndividuallySharedSpaceIDs: spaceIDs,
		ShareToAllSpaces:           share.ShareToAllSpaces,
	}

	return newclient.Post[ShareResult](client.HttpSession(), path, command)
}

// formatPublishedDate formats a date for the query string in UTC, so it has
// no "+" offset for the server to read as a space.
func formatPublishedDate(date time.Time) string {
	return date.UTC().Format(time.RFC3339)
}

// newModifyCommand builds the request body for Update. The server requires
// steps and parameters, so nil collections are sent as empty ones.
func newModifyCommand(processTemplate *ProcessTemplate, commitMessage string) modifyCommand {
	steps := processTemplate.Steps
	if steps == nil {
		steps = []*Step{}
	}

	parameters := make([]*Parameter, 0, len(processTemplate.Parameters))
	for _, parameter := range processTemplate.Parameters {
		if parameter == nil {
			continue
		}
		normalized := *parameter
		if normalized.DisplaySettings == nil {
			normalized.DisplaySettings = map[string]string{}
		}
		values := make([]*ParameterValue, 0, len(parameter.Values))
		for _, value := range parameter.Values {
			if value == nil {
				continue
			}
			normalizedValue := *value
			if normalizedValue.Scope == nil {
				normalizedValue.Scope = map[string][]string{}
			}
			values = append(values, &normalizedValue)
		}
		normalized.Values = values
		parameters = append(parameters, &normalized)
	}

	return modifyCommand{
		Slug:              processTemplate.Slug,
		GitRef:            processTemplate.GitRef,
		Name:              processTemplate.Name,
		Description:       processTemplate.Description,
		Icon:              processTemplate.Icon,
		Steps:             steps,
		Parameters:        parameters,
		ChangeDescription: commitMessage,
	}
}
