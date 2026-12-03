package e2e

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/githubconnections"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubgithubconnections"
)

// Creating a GitHub App connection needs a GitHub App installation and a user
// who has authorized the Octopus GitHub App, which an API key can't do. These
// tests check the requests reach the server and its errors come back.

func TestPlatformHubGitHubConnectionServiceErrors(t *testing.T) {
	octopusClient := getOctopusClient()
	require.NotNil(t, octopusClient)

	_, err := platformhubgithubconnections.List(octopusClient, 0, 1)
	require.NoError(t, err)

	id, err := platformhubgithubconnections.Add(octopusClient, "1", []string{"1"})
	assert.Error(t, err)
	assert.Empty(t, id)

	assert.Error(t, platformhubgithubconnections.Update(octopusClient, "GitHubAppConnections-999999", []string{"1"}))
	assert.Error(t, platformhubgithubconnections.Delete(octopusClient, "GitHubAppConnections-999999"))
}

func TestGitHubConnectionServiceErrors(t *testing.T) {
	octopusClient := getOctopusClient()
	require.NotNil(t, octopusClient)
	spaceID := getFirstSpaceID(t, octopusClient)

	connections, err := githubconnections.List(octopusClient, spaceID, 0, 1)
	require.NoError(t, err)
	assert.Equal(t, 1, connections.ItemsPerPage)

	id, err := githubconnections.Add(octopusClient, spaceID, "1", []string{"1"})
	assert.Error(t, err)
	assert.Empty(t, id)

	_, err = githubconnections.GetByID(octopusClient, spaceID, "GitHubAppConnections-999999")
	assert.Error(t, err)
	assert.Error(t, githubconnections.Update(octopusClient, spaceID, "GitHubAppConnections-999999", []string{"1"}))
	assert.Error(t, githubconnections.Delete(octopusClient, spaceID, "GitHubAppConnections-999999"))
}
