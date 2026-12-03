// Package templatedprojects reads and changes the project template details of
// projects created from Platform Hub project templates. A project is created
// from a project template by setting ProjectTemplateDetails on
// projects.Project before adding it.
package templatedprojects

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
)

// The server marks these routes as experimental, so they may change between
// server versions. The values status route is one the server provides for its
// own user interface rather than its public API.
const (
	summaryTemplate            = "/api/{spaceId}/projects/{projectId}/template/summary"
	parametersTemplate         = "/api/{spaceId}/projects/{projectId}{/gitRef}/template/parameters"
	valuesStatusTemplate       = "/bff/spaces/{spaceId}/projects/{projectId}{/gitRef}/template/valuesstatus"
	availableTemplatesTemplate = "/api/{spaceId}/projecttemplates{?partialName,skip,take}"
	versionSummaryTemplate     = "/api/{spaceId}/projecttemplates/{slug}/versionsummary"
)

type modifyParameterValuesCommand struct {
	ParameterValues   []*ParameterValue `json:"ParameterValues"`
	ChangeDescription string            `json:"ChangeDescription,omitempty"`
}

// GetSummary returns the project template version a project was created
// from. An empty spaceID uses the client's space.
func GetSummary(client newclient.Client, spaceID string, projectID string) (*TemplateSummary, error) {
	path, err := projectPath(client, summaryTemplate, spaceID, projectID, "")
	if err != nil {
		return nil, err
	}

	return newclient.Get[TemplateSummary](client.HttpSession(), path)
}

// GetParameters returns the parameters of the project template version a
// project uses and the values the project gives them. An empty spaceID uses
// the client's space.
func GetParameters(client newclient.Client, spaceID string, projectID string) (*Parameters, error) {
	path, err := projectPath(client, parametersTemplate, spaceID, projectID, "")
	if err != nil {
		return nil, err
	}

	return newclient.Get[Parameters](client.HttpSession(), path)
}

// GetParametersByGitRef returns the parameters and parameter values of a
// version controlled project at a Git reference. An empty spaceID uses the
// client's space.
func GetParametersByGitRef(client newclient.Client, spaceID string, projectID string, gitRef string) (*Parameters, error) {
	if internal.IsEmpty(gitRef) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("gitRef")
	}

	path, err := projectPath(client, parametersTemplate, spaceID, projectID, gitRef)
	if err != nil {
		return nil, err
	}

	return newclient.Get[Parameters](client.HttpSession(), path)
}

// UpdateParameterValues replaces the values a project gives its project
// template parameters and returns the stored values. An empty spaceID uses the
// client's space.
func UpdateParameterValues(client newclient.Client, spaceID string, projectID string, parameterValues []*ParameterValue) ([]*ParameterValue, error) {
	path, err := projectPath(client, parametersTemplate, spaceID, projectID, "")
	if err != nil {
		return nil, err
	}

	return putParameterValues(client, path, modifyParameterValuesCommand{ParameterValues: newParameterValues(parameterValues)})
}

// UpdateParameterValuesByGitRef replaces the parameter values of a version
// controlled project at a Git reference and commits the change with the given
// message. An empty spaceID uses the client's space.
func UpdateParameterValuesByGitRef(client newclient.Client, spaceID string, projectID string, gitRef string, parameterValues []*ParameterValue, commitMessage string) ([]*ParameterValue, error) {
	if internal.IsEmpty(gitRef) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("gitRef")
	}

	path, err := projectPath(client, parametersTemplate, spaceID, projectID, gitRef)
	if err != nil {
		return nil, err
	}

	return putParameterValues(client, path, modifyParameterValuesCommand{ParameterValues: newParameterValues(parameterValues), ChangeDescription: commitMessage})
}

// GetValuesStatus reports whether a project's parameter values are valid for
// the project template version it uses. The server provides this route for
// its own user interface, so it may change without notice. Older servers,
// including 2026.4.12760 and 2027.1.1476, don't have it and return a not
// found error. An empty spaceID uses the client's space.
func GetValuesStatus(client newclient.Client, spaceID string, projectID string) (*ValuesStatus, error) {
	path, err := projectPath(client, valuesStatusTemplate, spaceID, projectID, "")
	if err != nil {
		return nil, err
	}

	return newclient.Get[ValuesStatus](client.HttpSession(), path)
}

// GetValuesStatusByGitRef reports whether a version controlled project's
// parameter values at a Git reference are valid. See GetValuesStatus.
func GetValuesStatusByGitRef(client newclient.Client, spaceID string, projectID string, gitRef string) (*ValuesStatus, error) {
	if internal.IsEmpty(gitRef) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("gitRef")
	}

	path, err := projectPath(client, valuesStatusTemplate, spaceID, projectID, gitRef)
	if err != nil {
		return nil, err
	}

	return newclient.Get[ValuesStatus](client.HttpSession(), path)
}

// ListAvailableProjectTemplates returns a page of the project templates that
// are published and shared with a space.
func ListAvailableProjectTemplates(client newclient.Client, query AvailableProjectTemplatesQuery) (*AvailableProjectTemplatesQueryResult, error) {
	spaceID, err := internal.GetSpaceID(query.SpaceID, client.GetSpaceID())
	if err != nil {
		return nil, err
	}

	parameters := map[string]any{"spaceId": spaceID}
	if query.PartialName != "" {
		parameters["partialName"] = query.PartialName
	}
	if query.Skip > 0 {
		parameters["skip"] = query.Skip
	}
	if query.Take > 0 {
		parameters["take"] = query.Take
	}

	path, err := client.URITemplateCache().Expand(availableTemplatesTemplate, parameters)
	if err != nil {
		return nil, err
	}

	return newclient.Get[AvailableProjectTemplatesQueryResult](client.HttpSession(), path)
}

// GetVersionSummary returns the latest versions of a project template that
// are available to a space. An empty spaceID uses the client's space.
func GetVersionSummary(client newclient.Client, spaceID string, slug string) (*VersionSummary, error) {
	if internal.IsEmpty(slug) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("slug")
	}

	spaceID, err := internal.GetSpaceID(spaceID, client.GetSpaceID())
	if err != nil {
		return nil, err
	}

	path, err := client.URITemplateCache().Expand(versionSummaryTemplate, map[string]any{"spaceId": spaceID, "slug": slug})
	if err != nil {
		return nil, err
	}

	return newclient.Get[VersionSummary](client.HttpSession(), path)
}

func projectPath(client newclient.Client, uriTemplate string, spaceID string, projectID string, gitRef string) (string, error) {
	if internal.IsEmpty(projectID) {
		return "", internal.CreateRequiredParameterIsEmptyOrNilError("projectID")
	}

	spaceID, err := internal.GetSpaceID(spaceID, client.GetSpaceID())
	if err != nil {
		return "", err
	}

	parameters := map[string]any{"spaceId": spaceID, "projectId": projectID}
	if gitRef != "" {
		parameters["gitRef"] = gitRef
	}

	return client.URITemplateCache().Expand(uriTemplate, parameters)
}

func putParameterValues(client newclient.Client, path string, command modifyParameterValuesCommand) ([]*ParameterValue, error) {
	response, err := newclient.Put[[]*ParameterValue](client.HttpSession(), path, command)
	if err != nil {
		return nil, err
	}

	return *response, nil
}

func newParameterValues(parameterValues []*ParameterValue) []*ParameterValue {
	result := make([]*ParameterValue, 0, len(parameterValues))
	for _, parameterValue := range parameterValues {
		if parameterValue != nil {
			result = append(result, parameterValue)
		}
	}
	return result
}
