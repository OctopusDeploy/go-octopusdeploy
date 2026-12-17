package v2_test

import (
	"encoding/json"
	"testing"

	"github.com/kinbiko/jsonassert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/credentials"
	credentialsv2 "github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/credentials/v2"
	platformhubgitcredentialv2 "github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubgitcredential/v2"
)

func TestCreateCommandWithSshKeyMarshalJSON(t *testing.T) {
	keyName := "my-key"
	command := &platformhubgitcredentialv2.CreateCommand{
		Name: "SSH",
		Details: credentialsv2.SshKeyInput{
			Username:   "git",
			PrivateKey: core.NewSensitiveValue("private-key"),
			KeyName:    &keyName,
		},
	}

	commandAsJSON, err := json.Marshal(command)
	require.NoError(t, err)

	jsonassert.New(t).Assertf(string(commandAsJSON), `{
		"Name": "SSH",
		"Details": {
			"Type": "SshKey",
			"Username": "git",
			"PrivateKey": {"HasValue": true, "Hint": null, "NewValue": "private-key"},
			"KeyName": "my-key"
		}
	}`)
}

func TestGitCredentialWithSshKeyUnmarshalJSON(t *testing.T) {
	gitCredentialAsJSON := `{
		"Id": "GitCredentials-1",
		"Name": "SSH",
		"Description": "A description",
		"Details": {"Type": "SshKey", "Username": "git", "KeyName": "my-key", "PrivateKeyFingerprint": "SHA256:abc", "PrivateKey": {"HasValue": true}},
		"RepositoryRestrictions": {"Enabled": true, "AllowedRepositories": ["git@github.com:OctopusDeploy/Repo"]},
		"SetAuthorAsCommitter": false
	}`

	var gitCredential platformhubgitcredentialv2.GitCredential
	require.NoError(t, json.Unmarshal([]byte(gitCredentialAsJSON), &gitCredential))

	require.Equal(t, "GitCredentials-1", gitCredential.ID)
	require.Equal(t, "SSH", gitCredential.Name)
	require.Equal(t, "A description", gitCredential.Description)
	require.False(t, gitCredential.SetAuthorAsCommitter)
	require.Equal(t, &credentials.RepositoryRestrictions{
		Enabled:             true,
		AllowedRepositories: []string{"git@github.com:OctopusDeploy/Repo"},
	}, gitCredential.RepositoryRestrictions)
	require.Equal(t, &credentialsv2.SshKeyDetails{
		Username:              "git",
		KeyName:               "my-key",
		PrivateKeyFingerprint: "SHA256:abc",
	}, gitCredential.Details)
}
