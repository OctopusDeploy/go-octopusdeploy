package v2

import (
	"encoding/json"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/credentials"
)

// CreateCommand creates a Git credential.
type CreateCommand struct {
	SpaceID                string                              `json:"SpaceId,omitempty"`
	Name                   string                              `json:"Name"`
	Description            string                              `json:"Description,omitempty"`
	Details                DetailsInput                        `json:"Details"`
	RepositoryRestrictions *credentials.RepositoryRestrictions `json:"RepositoryRestrictions,omitempty"`
	SetAuthorAsCommitter   bool                                `json:"SetAuthorAsCommitter,omitempty"`
}

// ModifyCommand modifies a Git credential. The server cannot change the type of a Git credential.
type ModifyCommand struct {
	SpaceID     string       `json:"SpaceId,omitempty"`
	ID          string       `json:"Id"`
	Name        string       `json:"Name"`
	Description string       `json:"Description"`
	Details     DetailsInput `json:"Details"`

	// RepositoryRestrictions keeps the current restrictions when it is nil.
	RepositoryRestrictions *credentials.RepositoryRestrictions `json:"RepositoryRestrictions,omitempty"`

	// SetAuthorAsCommitter keeps the current value when it is nil.
	SetAuthorAsCommitter *bool `json:"SetAuthorAsCommitter,omitempty"`
}

// DetailsInput are the type-specific values that you send to create or modify a Git credential.
// The value is UsernamePasswordInput or SshKeyInput.
type DetailsInput interface {
	isDetailsInput()
}

// UsernamePasswordInput are the values of a username-password Git credential.
type UsernamePasswordInput struct {
	Username string               `json:"Username"`
	Password *core.SensitiveValue `json:"Password"`
}

func (UsernamePasswordInput) isDetailsInput() {}

// MarshalJSON adds the Git credential type to the JSON.
func (u UsernamePasswordInput) MarshalJSON() ([]byte, error) {
	type usernamePasswordInput UsernamePasswordInput
	return json.Marshal(struct {
		Type Type `json:"Type"`
		usernamePasswordInput
	}{
		Type:                  TypeUsernamePassword,
		usernamePasswordInput: usernamePasswordInput(u),
	})
}

// SshKeyInput are the values of an SSH key Git credential.
type SshKeyInput struct {
	// Username is optional. On modify, the server keeps the current username when this value is empty,
	// so you cannot clear the username.
	Username string `json:"Username,omitempty"`

	// PrivateKey is the private key in PEM or OpenSSH format. It is necessary for create and for modify.
	PrivateKey *core.SensitiveValue `json:"PrivateKey,omitempty"`

	// Passphrase decrypts an encrypted private key. The server does not keep the passphrase.
	Passphrase *core.SensitiveValue `json:"Passphrase,omitempty"`

	// KeyName is optional. On modify, the server keeps the current key name when this value is nil,
	// and clears the key name when this value points to an empty string.
	KeyName *string `json:"KeyName,omitempty"`
}

func (SshKeyInput) isDetailsInput() {}

// MarshalJSON adds the Git credential type to the JSON.
func (s SshKeyInput) MarshalJSON() ([]byte, error) {
	type sshKeyInput SshKeyInput
	return json.Marshal(struct {
		Type Type `json:"Type"`
		sshKeyInput
	}{
		Type:        TypeSshKey,
		sshKeyInput: sshKeyInput(s),
	})
}
