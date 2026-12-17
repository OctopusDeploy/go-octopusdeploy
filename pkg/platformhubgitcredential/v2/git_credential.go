package v2

import (
	"encoding/json"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/credentials"
	credentialsv2 "github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/credentials/v2"
)

// GitCredential is a Platform Hub Git credential that the v2 API returns.
type GitCredential struct {
	ID                     string                              `json:"Id"`
	Name                   string                              `json:"Name"`
	Description            string                              `json:"Description,omitempty"`
	Details                credentialsv2.Details               `json:"Details"`
	RepositoryRestrictions *credentials.RepositoryRestrictions `json:"RepositoryRestrictions"`
	SetAuthorAsCommitter   bool                                `json:"SetAuthorAsCommitter"`
}

// UnmarshalJSON sets the Platform Hub Git credential to its representation in JSON.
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

	details, err := credentialsv2.UnmarshalDetails(fields.Details)
	if err != nil {
		return err
	}
	g.Details = details

	return nil
}
