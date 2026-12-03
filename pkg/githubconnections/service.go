package githubconnections

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
)

const (
	connectionsTemplate = "/api/{spaceId}/github/connections{?skip,take}"
	connectionTemplate  = "/api/{spaceId}/github/connections/{id}"
)

// ConnectionDetails represents a single GitHub App connection in a space,
// including the repositories it grants access to.
type ConnectionDetails struct {
	ID                  string               `json:"Id"`
	SpaceID             string               `json:"SpaceId"`
	Status              ConnectionStatus     `json:"Status"`
	StatusUserMessage   string               `json:"StatusUserMessage,omitempty"`
	Installation        *Installation        `json:"Installation,omitempty"`
	Repositories        []*Repository        `json:"Repositories"`
	UnknownRepositories []*UnknownRepository `json:"UnknownRepositories"`
}

// ConnectionsQueryResult is a paginated collection of GitHub App connections in a space.
type ConnectionsQueryResult struct {
	Connections   []*Connection `json:"Connections"`
	ItemsPerPage  int           `json:"ItemsPerPage"`
	NumberOfPages int           `json:"NumberOfPages"`
	TotalResults  int           `json:"TotalResults"`
}

type createCommand struct {
	InstallationID string   `json:"InstallationId"`
	RepositoryIDs  []string `json:"RepositoryIds"`
}

type modifyCommand struct {
	RepositoryIDs []string `json:"RepositoryIds"`
}

// List returns a single page of the GitHub App connections in a space. The
// server requires both skip and take. An empty spaceID uses the client's space.
func List(client newclient.Client, spaceID string, skip int, take int) (*ConnectionsQueryResult, error) {
	spaceID, err := internal.GetSpaceID(spaceID, client.GetSpaceID())
	if err != nil {
		return nil, err
	}

	path, err := client.URITemplateCache().Expand(connectionsTemplate, map[string]any{"spaceId": spaceID, "skip": skip, "take": take})
	if err != nil {
		return nil, err
	}

	return newclient.Get[ConnectionsQueryResult](client.HttpSession(), path)
}

// GetByID returns the GitHub App connection with the given ID, along with the
// repositories it grants access to. An empty spaceID uses the client's space.
func GetByID(client newclient.Client, spaceID string, id string) (*ConnectionDetails, error) {
	if internal.IsEmpty(id) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("id")
	}

	path, err := connectionPath(client, spaceID, id)
	if err != nil {
		return nil, err
	}

	return newclient.Get[ConnectionDetails](client.HttpSession(), path)
}

// Add creates a GitHub App connection in a space for a GitHub App installation
// and returns the new connection's ID. The server checks the installation and
// repositories with GitHub using the GitHub token of the user making the
// request, so it fails for users, including API keys, that haven't authorized
// the Octopus GitHub App. An empty spaceID uses the client's space.
func Add(client newclient.Client, spaceID string, installationID string, repositoryIDs []string) (string, error) {
	if internal.IsEmpty(installationID) {
		return "", internal.CreateRequiredParameterIsEmptyOrNilError("installationID")
	}

	spaceID, err := internal.GetSpaceID(spaceID, client.GetSpaceID())
	if err != nil {
		return "", err
	}

	path, err := client.URITemplateCache().Expand(connectionsTemplate, map[string]any{"spaceId": spaceID})
	if err != nil {
		return "", err
	}

	command := createCommand{InstallationID: installationID, RepositoryIDs: nonNil(repositoryIDs)}
	id, err := newclient.Post[string](client.HttpSession(), path, command)
	if err != nil {
		return "", err
	}

	return *id, nil
}

// Update replaces the repositories a GitHub App connection grants access to.
// An empty spaceID uses the client's space.
func Update(client newclient.Client, spaceID string, id string, repositoryIDs []string) error {
	if internal.IsEmpty(id) {
		return internal.CreateRequiredParameterIsEmptyOrNilError("id")
	}

	path, err := connectionPath(client, spaceID, id)
	if err != nil {
		return err
	}

	_, err = newclient.Put[struct{}](client.HttpSession(), path, modifyCommand{RepositoryIDs: nonNil(repositoryIDs)})
	return err
}

// Delete deletes a GitHub App connection. An empty spaceID uses the client's space.
func Delete(client newclient.Client, spaceID string, id string) error {
	if internal.IsEmpty(id) {
		return internal.CreateRequiredParameterIsEmptyOrNilError("id")
	}

	path, err := connectionPath(client, spaceID, id)
	if err != nil {
		return err
	}

	return newclient.Delete(client.HttpSession(), path)
}

func connectionPath(client newclient.Client, spaceID string, id string) (string, error) {
	spaceID, err := internal.GetSpaceID(spaceID, client.GetSpaceID())
	if err != nil {
		return "", err
	}

	return client.URITemplateCache().Expand(connectionTemplate, map[string]any{"spaceId": spaceID, "id": id})
}

// nonNil returns an empty slice for nil, as the server requires the repository IDs.
func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
