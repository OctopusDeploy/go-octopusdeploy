package v2_test

import (
	"encoding/json"
	"testing"

	"github.com/kinbiko/jsonassert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/credentials"
	credentialsv2 "github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/credentials/v2"
)

func TestCreateCommandWithSshKeyMarshalJSON(t *testing.T) {
	keyName := "my-key"
	command := &credentialsv2.CreateCommand{
		SpaceID: "Spaces-1",
		Name:    "SSH",
		Details: credentialsv2.SshKeyInput{
			Username:   "git",
			PrivateKey: core.NewSensitiveValue("private-key"),
			Passphrase: core.NewSensitiveValue("passphrase"),
			KeyName:    &keyName,
		},
		RepositoryRestrictions: &credentials.RepositoryRestrictions{
			Enabled:             true,
			AllowedRepositories: []string{"git@github.com:OctopusDeploy/Repo"},
		},
	}

	commandAsJSON, err := json.Marshal(command)
	require.NoError(t, err)

	jsonassert.New(t).Assertf(string(commandAsJSON), `{
		"SpaceId": "Spaces-1",
		"Name": "SSH",
		"Details": {
			"Type": "SshKey",
			"Username": "git",
			"PrivateKey": {"HasValue": true, "Hint": null, "NewValue": "private-key"},
			"Passphrase": {"HasValue": true, "Hint": null, "NewValue": "passphrase"},
			"KeyName": "my-key"
		},
		"RepositoryRestrictions": {
			"Enabled": true,
			"AllowedRepositories": ["git@github.com:OctopusDeploy/Repo"]
		}
	}`)
}

func TestCreateCommandWithUsernamePasswordMarshalJSON(t *testing.T) {
	command := &credentialsv2.CreateCommand{
		Name: "Username and password",
		Details: credentialsv2.UsernamePasswordInput{
			Username: "user",
			Password: core.NewSensitiveValue("password"),
		},
	}

	commandAsJSON, err := json.Marshal(command)
	require.NoError(t, err)

	jsonassert.New(t).Assertf(string(commandAsJSON), `{
		"Name": "Username and password",
		"Details": {
			"Type": "UsernamePassword",
			"Username": "user",
			"Password": {"HasValue": true, "Hint": null, "NewValue": "password"}
		}
	}`)
}

func TestModifyCommandWithSshKeyMarshalJSON(t *testing.T) {
	emptyKeyName := ""

	tests := []struct {
		name         string
		keyName      *string
		expectedJSON string
	}{
		{
			name:    "nil key name keeps the current key name",
			keyName: nil,
			expectedJSON: `{
				"Id": "GitCredentials-1",
				"Name": "SSH",
				"Description": "",
				"Details": {
					"Type": "SshKey",
					"PrivateKey": {"HasValue": true, "Hint": null, "NewValue": "private-key"}
				}
			}`,
		},
		{
			name:    "empty key name clears the key name",
			keyName: &emptyKeyName,
			expectedJSON: `{
				"Id": "GitCredentials-1",
				"Name": "SSH",
				"Description": "",
				"Details": {
					"Type": "SshKey",
					"PrivateKey": {"HasValue": true, "Hint": null, "NewValue": "private-key"},
					"KeyName": ""
				}
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			command := &credentialsv2.ModifyCommand{
				ID:   "GitCredentials-1",
				Name: "SSH",
				Details: credentialsv2.SshKeyInput{
					PrivateKey: core.NewSensitiveValue("private-key"),
					KeyName:    tt.keyName,
				},
			}

			commandAsJSON, err := json.Marshal(command)
			require.NoError(t, err)

			jsonassert.New(t).Assertf(string(commandAsJSON), "%s", tt.expectedJSON)
		})
	}
}

func TestGitCredentialUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name            string
		detailsJSON     string
		expectedDetails credentialsv2.Details
	}{
		{
			name:        "SSH key",
			detailsJSON: `{"Type": "SshKey", "Username": "git", "KeyName": "my-key", "PrivateKeyFingerprint": "SHA256:abc", "PrivateKey": {"HasValue": true}}`,
			expectedDetails: &credentialsv2.SshKeyDetails{
				Username:              "git",
				KeyName:               "my-key",
				PrivateKeyFingerprint: "SHA256:abc",
			},
		},
		{
			name:            "username and password",
			detailsJSON:     `{"Type": "UsernamePassword", "Username": "user", "Password": {"HasValue": true}}`,
			expectedDetails: &credentialsv2.UsernamePasswordDetails{Username: "user"},
		},
		{
			name:            "unsupported type",
			detailsJSON:     `{"Type": "SomeNewType"}`,
			expectedDetails: &credentialsv2.UnsupportedDetails{CredentialType: "SomeNewType"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gitCredentialAsJSON := `{
				"Id": "GitCredentials-1",
				"SpaceId": "Spaces-1",
				"Name": "Credential",
				"Description": "A description",
				"Details": ` + tt.detailsJSON + `,
				"RepositoryRestrictions": {"Enabled": true, "AllowedRepositories": ["git@github.com:OctopusDeploy/Repo"]},
				"SetAuthorAsCommitter": true
			}`

			var gitCredential credentialsv2.GitCredential
			require.NoError(t, json.Unmarshal([]byte(gitCredentialAsJSON), &gitCredential))

			require.Equal(t, "GitCredentials-1", gitCredential.ID)
			require.Equal(t, "Spaces-1", gitCredential.SpaceID)
			require.Equal(t, "Credential", gitCredential.Name)
			require.Equal(t, "A description", gitCredential.Description)
			require.True(t, gitCredential.SetAuthorAsCommitter)
			require.Equal(t, &credentials.RepositoryRestrictions{
				Enabled:             true,
				AllowedRepositories: []string{"git@github.com:OctopusDeploy/Repo"},
			}, gitCredential.RepositoryRestrictions)
			require.Equal(t, tt.expectedDetails, gitCredential.Details)
		})
	}
}
