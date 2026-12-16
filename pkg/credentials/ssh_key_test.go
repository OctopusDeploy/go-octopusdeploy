package credentials_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/kinbiko/jsonassert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/credentials"
)

func TestSshKeyMarshalJSON(t *testing.T) {
	username := internal.GetRandomName()
	privateKey := internal.GetRandomName()
	passphrase := internal.GetRandomName()
	keyName := internal.GetRandomName()

	sshKey := credentials.NewSshKey(core.NewSensitiveValue(privateKey))
	sshKey.Username = username
	sshKey.Passphrase = core.NewSensitiveValue(passphrase)
	sshKey.KeyName = keyName

	sshKeyAsJSON, err := json.Marshal(sshKey)
	require.NoError(t, err)
	require.NotNil(t, sshKeyAsJSON)

	expectedJSON := fmt.Sprintf(`{
		"Username": "%s",
		"PrivateKey": {
			"HasValue": true,
			"Hint": null,
			"NewValue": "%s"
		},
		"Passphrase": {
			"HasValue": true,
			"Hint": null,
			"NewValue": "%s"
		},
		"KeyName": "%s",
		"Type": "%s"
	}`, username, privateKey, passphrase, keyName, credentials.GitCredentialTypeSshKey)

	jsonassert.New(t).Assertf(expectedJSON, "%s", string(sshKeyAsJSON))
}

func TestResourceWithSshKeyUnmarshalJSON(t *testing.T) {
	username := internal.GetRandomName()
	keyName := internal.GetRandomName()
	fingerprint := internal.GetRandomName()

	resourceAsJSON := fmt.Sprintf(`{
		"Id": "GitCredentials-1",
		"SpaceId": "Spaces-1",
		"Name": "SSH",
		"Details": {
			"Type": "SshKey",
			"Username": "%s",
			"KeyName": "%s",
			"PrivateKeyFingerprint": "%s"
		},
		"RepositoryRestrictions": {
			"Enabled": false,
			"AllowedRepositories": []
		}
	}`, username, keyName, fingerprint)

	var resource credentials.Resource
	require.NoError(t, json.Unmarshal([]byte(resourceAsJSON), &resource))

	sshKey, ok := resource.Details.(*credentials.SshKey)
	require.True(t, ok)
	require.Equal(t, credentials.GitCredentialTypeSshKey, sshKey.Type())
	require.Equal(t, username, sshKey.Username)
	require.Equal(t, keyName, sshKey.KeyName)
	require.Equal(t, fingerprint, sshKey.PrivateKeyFingerprint)
}
