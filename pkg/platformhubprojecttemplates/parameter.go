package platformhubprojecttemplates

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
)

const parametersTemplate = "/api/platformhub/{gitRef}/projecttemplates/{slug}/parameters"

// Parameter is a parameter that projects created from a project template
// provide a value for. Unlike a process template parameter, it can't be
// marked optional and its default values are plain strings.
type Parameter struct {
	Name     string `json:"Name"`
	Label    string `json:"Label,omitempty"`
	HelpText string `json:"HelpText,omitempty"`
	// DisplaySettings sets how the parameter is shown, for example
	// {"Octopus.ControlType": "Environments"}.
	DisplaySettings map[string]string `json:"DisplaySettings"`
	// Values are the default values of the parameter.
	Values []*ParameterValue `json:"Values"`
}

// ParameterValue is a default value of a project template parameter and the
// scope it applies to.
type ParameterValue struct {
	Value string `json:"Value"`
	// Scope maps a scope field name to its values.
	Scope map[string][]string `json:"Scope"`
}

// ParameterSet is the parameters of a project template.
type ParameterSet struct {
	ProjectTemplateSlug string       `json:"ProjectTemplateSlug"`
	Parameters          []*Parameter `json:"Parameters"`
}

type modifyParameterSetCommand struct {
	GitRef            string       `json:"GitRef"`
	TemplateSlug      string       `json:"TemplateSlug"`
	ParameterSet      ParameterSet `json:"ParameterSet"`
	ChangeDescription string       `json:"ChangeDescription,omitempty"`
}

// GetParameterSet returns the parameters of a project template at a Git reference.
func GetParameterSet(client newclient.Client, gitRef string, slug string) (*ParameterSet, error) {
	if internal.IsEmpty(gitRef) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("gitRef")
	}
	if internal.IsEmpty(slug) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("slug")
	}

	path, err := client.URITemplateCache().Expand(parametersTemplate, map[string]any{"gitRef": gitRef, "slug": slug})
	if err != nil {
		return nil, err
	}

	return newclient.Get[ParameterSet](client.HttpSession(), path)
}

// UpdateParameterSet replaces the parameters of a project template at a Git
// reference and commits the change with the given message.
func UpdateParameterSet(client newclient.Client, gitRef string, parameterSet *ParameterSet, commitMessage string) (*ParameterSet, error) {
	if internal.IsEmpty(gitRef) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("gitRef")
	}
	if parameterSet == nil {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("parameterSet")
	}
	if internal.IsEmpty(parameterSet.ProjectTemplateSlug) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("ProjectTemplateSlug")
	}

	path, err := client.URITemplateCache().Expand(parametersTemplate, map[string]any{"gitRef": gitRef, "slug": parameterSet.ProjectTemplateSlug})
	if err != nil {
		return nil, err
	}

	parameters := make([]*Parameter, 0, len(parameterSet.Parameters))
	for _, parameter := range parameterSet.Parameters {
		if parameter == nil {
			continue
		}
		parameters = append(parameters, newParameter(parameter))
	}

	command := modifyParameterSetCommand{
		GitRef:            gitRef,
		TemplateSlug:      parameterSet.ProjectTemplateSlug,
		ParameterSet:      ParameterSet{ProjectTemplateSlug: parameterSet.ProjectTemplateSlug, Parameters: parameters},
		ChangeDescription: commitMessage,
	}

	return newclient.Put[ParameterSet](client.HttpSession(), path, command)
}

// newParameter copies a parameter, sending empty display settings and scopes
// rather than null.
func newParameter(parameter *Parameter) *Parameter {
	copied := *parameter
	if copied.DisplaySettings == nil {
		copied.DisplaySettings = map[string]string{}
	}
	if parameter.Values != nil {
		copied.Values = make([]*ParameterValue, 0, len(parameter.Values))
		for _, value := range parameter.Values {
			if value == nil {
				continue
			}
			copiedValue := *value
			if copiedValue.Scope == nil {
				copiedValue.Scope = map[string][]string{}
			}
			copied.Values = append(copied.Values, &copiedValue)
		}
	}
	return &copied
}
