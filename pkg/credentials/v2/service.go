package v2

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/constants"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/resources"
)

const template = "/api/{spaceId}/git-credentials{/id}/v2{?skip,take,name}"

// The v2 API has no delete route, so DeleteByID uses the v1 route.
const deleteTemplate = "/api/{spaceId}/git-credentials/{id}"

type createResponse struct {
	ID string `json:"Id"`
}

type getByIDResponse struct {
	GitCredential *GitCredential `json:"GitCredential"`
}

type modifyResponse struct{}

// Add creates a Git credential, then returns the Git credential that the server saved.
func Add(client newclient.Client, command *CreateCommand) (*GitCredential, error) {
	if command == nil {
		return nil, internal.CreateInvalidParameterError(constants.OperationAdd, constants.ParameterGitCredential)
	}

	response, err := newclient.Add[createResponse](client, template, command.SpaceID, command)
	if err != nil {
		return nil, err
	}

	return GetByID(client, command.SpaceID, response.ID)
}

// Get returns the Git credentials that match the query.
func Get(client newclient.Client, spaceID string, query Query) (*resources.Resources[*GitCredential], error) {
	return newclient.GetByQuery[GitCredential](client, template, spaceID, query)
}

// GetByID returns the Git credential that has the ID. If the server cannot find it, it returns nil and an error.
func GetByID(client newclient.Client, spaceID string, ID string) (*GitCredential, error) {
	response, err := newclient.GetByID[getByIDResponse](client, template, spaceID, ID)
	if err != nil {
		return nil, err
	}

	return response.GitCredential, nil
}

// Update modifies a Git credential, then returns the Git credential that the server saved.
func Update(client newclient.Client, command *ModifyCommand) (*GitCredential, error) {
	if command == nil {
		return nil, internal.CreateInvalidParameterError(constants.OperationUpdate, constants.ParameterGitCredential)
	}

	_, err := newclient.Update[modifyResponse](client, template, command.SpaceID, command.ID, command)
	if err != nil {
		return nil, err
	}

	return GetByID(client, command.SpaceID, command.ID)
}

// DeleteByID deletes the Git credential that has the ID.
func DeleteByID(client newclient.Client, spaceID string, ID string) error {
	return newclient.DeleteByID(client, deleteTemplate, spaceID, ID)
}
