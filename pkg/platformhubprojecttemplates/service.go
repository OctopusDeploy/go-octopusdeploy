package platformhubprojecttemplates

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprocesstemplates"
)

// The server marks every project template route except sharing as
// experimental, so these may change between server versions. Deleting is only
// served under the /api/experimental prefix.
const (
	template              = "/api/platformhub/{gitRef}/projecttemplates{/slug}{?skip,take,partialName}"
	deleteTemplate        = "/api/experimental/platformhub/{gitRef}/projecttemplates/{slug}{?changeDescription,deleteAllVersions}"
	createVersionTemplate = "/api/platformhub/{gitRef}/projecttemplates/{slug}/versions"
	versionsTemplate      = "/api/platformhub/projecttemplates/{slug}/versions{?skip,take}"
	sharingTemplate       = "/api/platformhub/projecttemplates/{slug}/share"
	shareTemplate         = "/api/platformhub/{gitRef}/projecttemplates/{slug}/share"
	linkTemplate          = "/api/platformhub/{gitRef}/projecttemplates/{slug}/link"
	// publishedRefsTemplate is a route the server provides for its own user
	// interface rather than its public API.
	publishedRefsTemplate = "/bff/platformhub/projecttemplates/{slug}/published-refs"
)

// PublishedRef is a Git reference that versions of a project template were
// published from.
type PublishedRef struct {
	// Name is the short name, for example "main".
	Name string `json:"Name"`
	// CanonicalName is the full name, for example "refs/heads/main".
	CanonicalName string `json:"CanonicalName"`
}

type linkResponse struct {
	Link string `json:"Link"`
}

// ProjectTemplateDraft holds what is needed to create a project template. The
// server generates the slug from the name.
type ProjectTemplateDraft struct {
	GitRef      string
	Name        string
	Description string
	Icon        *platformhubprocesstemplates.Icon
	// StarterTemplateID populates the new template from a built-in starter
	// template. When empty the template is created without steps.
	StarterTemplateID string
	// UseManagedChannelsAndLifecycles controls whether the template manages
	// the channels and lifecycles of its projects. The server defaults to true.
	UseManagedChannelsAndLifecycles *bool
}

// ProjectTemplatesQuery represents the query parameters for listing project templates.
type ProjectTemplatesQuery struct {
	GitRef      string
	PartialName string
	Skip        int
	Take        int
}

// ProjectTemplatesQueryResult is a page of project templates.
type ProjectTemplatesQueryResult struct {
	ProjectTemplates          []*ProjectTemplateSummary `json:"ProjectTemplates"`
	TotalResults              int                       `json:"TotalResults"`
	ItemsPerPage              int                       `json:"ItemsPerPage"`
	TotalNoOfProjectTemplates int                       `json:"TotalNoOfProjectTemplates"`
}

// DeleteOptions are the optional settings for deleting a project template.
type DeleteOptions struct {
	// ChangeDescription is the Git commit message.
	ChangeDescription string
	// DeleteAllVersions also deletes versions published from other branches,
	// tags and commits.
	DeleteAllVersions bool
}

// VersionDraft holds what is needed to create a project template version.
type VersionDraft struct {
	GitRef string
	Slug   string
	// Version must be a semantic version. A pre-release version, for example
	// 1.0.0-beta.1, creates a pre-release.
	Version      string
	ReleaseNotes string
}

// VersionsQuery represents the query parameters for listing published versions
// of a project template. The server requires skip and take, so Take defaults
// to 30 when zero.
type VersionsQuery struct {
	Slug string
	Skip int
	Take int
}

// Share describes the spaces to share a project template with. Spaces that
// were shared before and aren't listed are unshared.
type Share struct {
	GitRef                     string
	Slug                       string
	IndividuallySharedSpaceIDs []string
	ShareToAllSpaces           bool
}

type createCommand struct {
	GitRef                          string                            `json:"GitRef"`
	Name                            string                            `json:"Name"`
	Description                     string                            `json:"Description,omitempty"`
	Icon                            *platformhubprocesstemplates.Icon `json:"Icon,omitempty"`
	ChangeDescription               string                            `json:"ChangeDescription,omitempty"`
	StarterTemplateID               string                            `json:"StarterTemplateId,omitempty"`
	UseManagedChannelsAndLifecycles *bool                             `json:"UseManagedChannelsAndLifecycles,omitempty"`
}

type modifyCommand struct {
	Slug                   string                            `json:"Slug"`
	GitRef                 string                            `json:"GitRef"`
	Name                   string                            `json:"Name"`
	Description            string                            `json:"Description,omitempty"`
	Icon                   *platformhubprocesstemplates.Icon `json:"Icon,omitempty"`
	ChangeDescription      string                            `json:"ChangeDescription,omitempty"`
	TenantedDeploymentMode core.TenantedDeploymentMode       `json:"TenantedDeploymentMode,omitempty"`
	Persistence            string                            `json:"Persistence,omitempty"`
	Lifecycle              string                            `json:"Lifecycle,omitempty"`
	// ManagedTemplateResources is sent as null when nil, which leaves the
	// setting as it is, and as an empty list to stop managing everything.
	ManagedTemplateResources []string `json:"ManagedTemplateResources"`
}

type createVersionCommand struct {
	Slug         string `json:"Slug"`
	GitRef       string `json:"GitRef"`
	Version      string `json:"Version"`
	ReleaseNotes string `json:"ReleaseNotes,omitempty"`
}

type versionsResponse struct {
	ProjectTemplateVersions []*ProjectTemplateVersion `json:"ProjectTemplateVersions"`
}

type shareCommand struct {
	Slug                       string   `json:"Slug"`
	GitRef                     string   `json:"GitRef"`
	IndividuallySharedSpaceIDs []string `json:"IndividuallySharedSpaceIds"`
	ShareToAllSpaces           bool     `json:"ShareToAllSpaces"`
}

// Add creates a project template in Platform Hub Git and commits it with the given message.
func Add(client newclient.Client, draft ProjectTemplateDraft, commitMessage string) (*ProjectTemplate, error) {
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
		GitRef:                          draft.GitRef,
		Name:                            draft.Name,
		Description:                     draft.Description,
		Icon:                            draft.Icon,
		ChangeDescription:               commitMessage,
		StarterTemplateID:               draft.StarterTemplateID,
		UseManagedChannelsAndLifecycles: draft.UseManagedChannelsAndLifecycles,
	}

	return newclient.Post[ProjectTemplate](client.HttpSession(), path, command)
}

// GetBySlug returns the project template with the given slug at the given Git reference.
func GetBySlug(client newclient.Client, gitRef string, slug string) (*ProjectTemplate, error) {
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

	return newclient.Get[ProjectTemplate](client.HttpSession(), path)
}

// List returns a page of the project templates at a Git reference.
func List(client newclient.Client, query ProjectTemplatesQuery) (*ProjectTemplatesQueryResult, error) {
	if internal.IsEmpty(query.GitRef) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("GitRef")
	}

	parameters := map[string]any{"gitRef": query.GitRef}
	if query.PartialName != "" {
		parameters["partialName"] = query.PartialName
	}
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

	return newclient.Get[ProjectTemplatesQueryResult](client.HttpSession(), path)
}

// Update changes the settings of a project template and commits the change
// with the given message. Empty TenantedDeploymentMode, Persistence and
// Lifecycle values and a nil ManagedTemplateResources leave those settings as
// they are, while an empty description or a nil icon clears it. The
// deployment process isn't changed.
func Update(client newclient.Client, projectTemplate *ProjectTemplate, commitMessage string) (*ProjectTemplate, error) {
	if projectTemplate == nil {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("projectTemplate")
	}
	if internal.IsEmpty(projectTemplate.GitRef) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("GitRef")
	}
	if internal.IsEmpty(projectTemplate.Slug) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("Slug")
	}
	if internal.IsEmpty(projectTemplate.Name) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("Name")
	}

	path, err := client.URITemplateCache().Expand(template, map[string]any{"gitRef": projectTemplate.GitRef, "slug": projectTemplate.Slug})
	if err != nil {
		return nil, err
	}

	command := modifyCommand{
		Slug:                     projectTemplate.Slug,
		GitRef:                   projectTemplate.GitRef,
		Name:                     projectTemplate.Name,
		Description:              projectTemplate.Description,
		Icon:                     projectTemplate.Icon,
		ChangeDescription:        commitMessage,
		TenantedDeploymentMode:   projectTemplate.TenantedDeploymentMode,
		Persistence:              projectTemplate.Persistence,
		Lifecycle:                projectTemplate.Lifecycle,
		ManagedTemplateResources: projectTemplate.ManagedTemplateResources,
	}

	return newclient.Put[ProjectTemplate](client.HttpSession(), path, command)
}

// Delete deletes a project template from a Git branch.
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

// CreateVersion publishes the project template at a Git reference as a new version.
func CreateVersion(client newclient.Client, draft VersionDraft) (*ProjectTemplateVersion, error) {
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
		ReleaseNotes: draft.ReleaseNotes,
	}

	return newclient.Post[ProjectTemplateVersion](client.HttpSession(), path, command)
}

// ListVersions returns a page of the published versions of a project template.
func ListVersions(client newclient.Client, query VersionsQuery) ([]*ProjectTemplateVersion, error) {
	if internal.IsEmpty(query.Slug) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("Slug")
	}

	take := query.Take
	if take <= 0 {
		take = 30
	}

	path, err := client.URITemplateCache().Expand(versionsTemplate, map[string]any{"slug": query.Slug, "skip": query.Skip, "take": take})
	if err != nil {
		return nil, err
	}

	response, err := newclient.Get[versionsResponse](client.HttpSession(), path)
	if err != nil {
		return nil, err
	}

	return response.ProjectTemplateVersions, nil
}

// GetSharingConfiguration returns the spaces a project template is shared with.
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

// ShareWithSpaces sets the spaces a project template is shared with.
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

// GetLink returns a link to the project template's files in its Git
// provider's web interface. It is empty when the server can't link to the
// repository, for example when it isn't an HTTPS URL of a provider the server
// knows.
func GetLink(client newclient.Client, gitRef string, slug string) (string, error) {
	if internal.IsEmpty(gitRef) {
		return "", internal.CreateRequiredParameterIsEmptyOrNilError("gitRef")
	}
	if internal.IsEmpty(slug) {
		return "", internal.CreateRequiredParameterIsEmptyOrNilError("slug")
	}

	path, err := client.URITemplateCache().Expand(linkTemplate, map[string]any{"gitRef": gitRef, "slug": slug})
	if err != nil {
		return "", err
	}

	response, err := newclient.Get[linkResponse](client.HttpSession(), path)
	if err != nil {
		return "", err
	}

	return response.Link, nil
}

// ListPublishedRefs returns the Git references that versions of a project
// template were published from. The server provides this route for its own
// user interface, so it may change without notice. Older servers, including
// 2026.4.12760, don't have it and return a not found error.
func ListPublishedRefs(client newclient.Client, slug string) ([]*PublishedRef, error) {
	if internal.IsEmpty(slug) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("slug")
	}

	path, err := client.URITemplateCache().Expand(publishedRefsTemplate, map[string]any{"slug": slug})
	if err != nil {
		return nil, err
	}

	response, err := newclient.Get[[]*PublishedRef](client.HttpSession(), path)
	if err != nil {
		return nil, err
	}

	return *response, nil
}
