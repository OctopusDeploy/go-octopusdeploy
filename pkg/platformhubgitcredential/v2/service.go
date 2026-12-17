package v2

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/resources"
)

const template = "/api/platformhub/git-credentials{/id}/v2{?skip,take,name}"

// The v2 API has no delete route, so DeleteByID uses the v1 route.
const deleteTemplate = "/api/platformhub/git-credentials/{id}"

type createResponse struct {
	ID string `json:"Id"`
}

type modifyResponse struct{}

// Add creates a Platform Hub Git credential, then returns the Git credential that the server saved.
func Add(client newclient.Client, command *CreateCommand) (*GitCredential, error) {
	if command == nil {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("command")
	}

	path, err := client.URITemplateCache().Expand(template, map[string]any{})
	if err != nil {
		return nil, err
	}

	response, err := newclient.Post[createResponse](client.HttpSession(), path, command)
	if err != nil {
		return nil, err
	}

	return GetByID(client, response.ID)
}

// Get returns the Platform Hub Git credentials that match the query.
func Get(client newclient.Client, query Query) (*resources.Resources[*GitCredential], error) {
	path, err := client.URITemplateCache().Expand(template, query)
	if err != nil {
		return nil, err
	}

	return newclient.Get[resources.Resources[*GitCredential]](client.HttpSession(), path)
}

// GetByID returns the Platform Hub Git credential that has the ID. If the server cannot find it, it returns nil and an error.
func GetByID(client newclient.Client, id string) (*GitCredential, error) {
	if id == "" {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("id")
	}

	path, err := client.URITemplateCache().Expand(template, map[string]any{"id": id})
	if err != nil {
		return nil, err
	}

	return newclient.Get[GitCredential](client.HttpSession(), path)
}

// Update modifies a Platform Hub Git credential, then returns the Git credential that the server saved.
func Update(client newclient.Client, command *ModifyCommand) (*GitCredential, error) {
	if command == nil {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("command")
	}

	if command.ID == "" {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("command.ID")
	}

	path, err := client.URITemplateCache().Expand(template, map[string]any{"id": command.ID})
	if err != nil {
		return nil, err
	}

	_, err = newclient.Put[modifyResponse](client.HttpSession(), path, command)
	if err != nil {
		return nil, err
	}

	return GetByID(client, command.ID)
}

// DeleteByID deletes the Platform Hub Git credential that has the ID.
func DeleteByID(client newclient.Client, id string) error {
	if id == "" {
		return internal.CreateRequiredParameterIsEmptyOrNilError("id")
	}

	path, err := client.URITemplateCache().Expand(deleteTemplate, map[string]any{"id": id})
	if err != nil {
		return err
	}

	return newclient.Delete(client.HttpSession(), path)
}
