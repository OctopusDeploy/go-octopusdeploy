package v2

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/credentials"
	credentialsv2 "github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/credentials/v2"
)

// CreateCommand creates a Platform Hub Git credential.
type CreateCommand struct {
	Name                   string                              `json:"Name"`
	Description            string                              `json:"Description,omitempty"`
	Details                credentialsv2.DetailsInput          `json:"Details"`
	RepositoryRestrictions *credentials.RepositoryRestrictions `json:"RepositoryRestrictions,omitempty"`
	SetAuthorAsCommitter   bool                                `json:"SetAuthorAsCommitter,omitempty"`
}

// ModifyCommand modifies a Platform Hub Git credential. The server cannot change the type of a Git credential.
type ModifyCommand struct {
	ID          string                     `json:"Id"`
	Name        string                     `json:"Name"`
	Description string                     `json:"Description"`
	Details     credentialsv2.DetailsInput `json:"Details"`

	// RepositoryRestrictions keeps the current restrictions when it is nil.
	RepositoryRestrictions *credentials.RepositoryRestrictions `json:"RepositoryRestrictions,omitempty"`

	// SetAuthorAsCommitter keeps the current value when it is nil.
	SetAuthorAsCommitter *bool `json:"SetAuthorAsCommitter,omitempty"`
}
