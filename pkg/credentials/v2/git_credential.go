package v2

import (
	"encoding/json"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/credentials"
)

// GitCredential is a Git credential that the v2 API returns.
type GitCredential struct {
	ID                     string                              `json:"Id"`
	SpaceID                string                              `json:"SpaceId"`
	Name                   string                              `json:"Name"`
	Description            string                              `json:"Description,omitempty"`
	Details                Details                             `json:"Details"`
	RepositoryRestrictions *credentials.RepositoryRestrictions `json:"RepositoryRestrictions"`
	SetAuthorAsCommitter   bool                                `json:"SetAuthorAsCommitter"`
}

// Details are the type-specific values of a Git credential that the v2 API returns.
// The value is *UsernamePasswordDetails, *SshKeyDetails or *UnsupportedDetails.
type Details interface {
	Type() Type
}

// UsernamePasswordDetails are the values of a username-password Git credential.
// The server does not return the password.
type UsernamePasswordDetails struct {
	Username string `json:"Username"`
}

func (u *UsernamePasswordDetails) Type() Type {
	return TypeUsernamePassword
}

// SshKeyDetails are the values of an SSH key Git credential.
// The server does not return the private key or the passphrase.
type SshKeyDetails struct {
	Username              string `json:"Username"`
	KeyName               string `json:"KeyName"`
	PrivateKeyFingerprint string `json:"PrivateKeyFingerprint"`
}

func (s *SshKeyDetails) Type() Type {
	return TypeSshKey
}

// UnsupportedDetails are the details of a Git credential type that this package does not know.
type UnsupportedDetails struct {
	CredentialType Type
}

func (u *UnsupportedDetails) Type() Type {
	return u.CredentialType
}

// UnmarshalJSON sets the Git credential to its representation in JSON.
func (g *GitCredential) UnmarshalJSON(b []byte) error {
	type gitCredential GitCredential
	fields := struct {
		Details json.RawMessage `json:"Details"`
		*gitCredential
	}{
		gitCredential: (*gitCredential)(g),
	}
	if err := json.Unmarshal(b, &fields); err != nil {
		return err
	}

	details, err := UnmarshalDetails(fields.Details)
	if err != nil {
		return err
	}
	g.Details = details

	return nil
}

// UnmarshalDetails reads the details of a Git credential from the v2 API. It returns nil for empty or null JSON.
func UnmarshalDetails(b json.RawMessage) (Details, error) {
	if len(b) == 0 || string(b) == "null" {
		return nil, nil
	}

	var detailsType struct {
		Type Type `json:"Type"`
	}
	if err := json.Unmarshal(b, &detailsType); err != nil {
		return nil, err
	}

	switch detailsType.Type {
	case TypeUsernamePassword:
		var details UsernamePasswordDetails
		if err := json.Unmarshal(b, &details); err != nil {
			return nil, err
		}
		return &details, nil
	case TypeSshKey:
		var details SshKeyDetails
		if err := json.Unmarshal(b, &details); err != nil {
			return nil, err
		}
		return &details, nil
	default:
		return &UnsupportedDetails{CredentialType: detailsType.Type}, nil
	}
}
