package credentials

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
)

// SshKey defines an SSH key Git credential.
type SshKey struct {
	Username              string               `json:"Username,omitempty"`
	PrivateKey            *core.SensitiveValue `json:"PrivateKey,omitempty"`
	Passphrase            *core.SensitiveValue `json:"Passphrase,omitempty"`
	KeyName               string               `json:"KeyName,omitempty"`
	PrivateKeyFingerprint string               `json:"PrivateKeyFingerprint,omitempty"`

	gitCredential
}

// NewSshKey creates and initializes an SSH key Git credential.
func NewSshKey(privateKey *core.SensitiveValue) *SshKey {
	return &SshKey{
		PrivateKey: privateKey,
		gitCredential: gitCredential{
			CredentialType: GitCredentialTypeSshKey,
		},
	}
}

// Type returns the type for this Git credential.
func (s *SshKey) Type() Type {
	return s.CredentialType
}

var _ GitCredential = &SshKey{}
