package platformhubgithubconnections

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/githubconnections"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
)

const (
	connectionsPath      = "/api/platformhub/github/connections"
	connectionsTemplate  = "/api/platformhub/github/connections{?skip,take}"
	connectionTemplate   = "/api/platformhub/github/connections/{id}"
	repositoriesTemplate = "/api/platformhub/github/connections/{connectionId}/repositories"
)

// ConnectionDetails represents a single Platform Hub GitHub App connection, including the
// repositories it grants access to which githubconnections.Connection doesn't include.
type ConnectionDetails struct {
	ID                  string                                 `json:"Id"`
	Status              githubconnections.ConnectionStatus     `json:"Status"`
	StatusUserMessage   string                                 `json:"StatusUserMessage,omitempty"`
	Installation        *githubconnections.Installation        `json:"Installation,omitempty"`
	Repositories        []*githubconnections.Repository        `json:"Repositories"`
	UnknownRepositories []*githubconnections.UnknownRepository `json:"UnknownRepositories"`
}

// ConnectionsQuery represents the query parameters for listing connections. Both skip and take are required.
type ConnectionsQuery struct {
	Skip int `uri:"skip" json:"skip"`
	Take int `uri:"take" json:"take"`
}

// ConnectionsQueryResult is a paginated collection of Platform Hub GitHub App connections.
type ConnectionsQueryResult struct {
	Connections   []*githubconnections.Connection `json:"Connections"`
	ItemsPerPage  int                             `json:"ItemsPerPage"`
	NumberOfPages int                             `json:"NumberOfPages"`
	TotalResults  int                             `json:"TotalResults"`
}

// List returns a single page of Platform Hub GitHub App connections.
func List(client newclient.Client, skip int, take int) (*ConnectionsQueryResult, error) {
	path, err := client.URITemplateCache().Expand(connectionsTemplate, ConnectionsQuery{Skip: skip, Take: take})
	if err != nil {
		return nil, err
	}

	return newclient.Get[ConnectionsQueryResult](client.HttpSession(), path)
}

// GetByID returns the Platform Hub GitHub App connection with the given ID, along with the
// repositories it grants access to.
func GetByID(client newclient.Client, id string) (*ConnectionDetails, error) {
	if internal.IsEmpty(id) {
		return nil, internal.CreateInvalidParameterError("GetByID", "id")
	}

	path, err := client.URITemplateCache().Expand(connectionTemplate, map[string]any{"id": id})
	if err != nil {
		return nil, err
	}

	return newclient.Get[ConnectionDetails](client.HttpSession(), path)
}

type repositoriesResponse struct {
	Repositories []*githubconnections.Repository `json:"Repositories"`
}

// GetRepositories returns the GitHub repositories reachable through the given connection.
func GetRepositories(client newclient.Client, connectionID string) ([]*githubconnections.Repository, error) {
	if internal.IsEmpty(connectionID) {
		return nil, internal.CreateInvalidParameterError("GetRepositories", "connectionID")
	}

	path, err := client.URITemplateCache().Expand(repositoriesTemplate, map[string]any{"connectionId": connectionID})
	if err != nil {
		return nil, err
	}

	response, err := newclient.Get[repositoriesResponse](client.HttpSession(), path)
	if err != nil {
		return nil, err
	}

	return response.Repositories, nil
}

type createCommand struct {
	InstallationID string   `json:"InstallationId"`
	RepositoryIDs  []string `json:"RepositoryIds"`
}

type modifyCommand struct {
	RepositoryIDs []string `json:"RepositoryIds"`
}

// Add creates a Platform Hub GitHub App connection for a GitHub App
// installation and returns the new connection's ID. The server checks the
// installation and repositories with GitHub using the GitHub token of the
// user making the request, so it fails for users, including API keys, that
// haven't authorized the Octopus GitHub App.
func Add(client newclient.Client, installationID string, repositoryIDs []string) (string, error) {
	if internal.IsEmpty(installationID) {
		return "", internal.CreateRequiredParameterIsEmptyOrNilError("installationID")
	}

	command := createCommand{InstallationID: installationID, RepositoryIDs: nonNil(repositoryIDs)}
	id, err := newclient.Post[string](client.HttpSession(), connectionsPath, command)
	if err != nil {
		return "", err
	}

	return *id, nil
}

// Update replaces the repositories a Platform Hub GitHub App connection grants access to.
func Update(client newclient.Client, id string, repositoryIDs []string) error {
	if internal.IsEmpty(id) {
		return internal.CreateRequiredParameterIsEmptyOrNilError("id")
	}

	path, err := client.URITemplateCache().Expand(connectionTemplate, map[string]any{"id": id})
	if err != nil {
		return err
	}

	_, err = newclient.Put[struct{}](client.HttpSession(), path, modifyCommand{RepositoryIDs: nonNil(repositoryIDs)})
	return err
}

// Delete deletes a Platform Hub GitHub App connection.
func Delete(client newclient.Client, id string) error {
	if internal.IsEmpty(id) {
		return internal.CreateRequiredParameterIsEmptyOrNilError("id")
	}

	path, err := client.URITemplateCache().Expand(connectionTemplate, map[string]any{"id": id})
	if err != nil {
		return err
	}

	return newclient.Delete(client.HttpSession(), path)
}

// nonNil returns an empty slice for nil, as the server requires the repository IDs.
func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
