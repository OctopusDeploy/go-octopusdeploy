package platformhubcertificates

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/certificates"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/resources"
)

const (
	template          = "/api/platformhub/certificates{/id}{?skip,take,search,archived,partialName,ids,firstResult,orderBy}"
	archiveTemplate   = "/api/platformhub/certificates/{id}/archive"
	unarchiveTemplate = "/api/platformhub/certificates/{id}/unarchive"
	replaceTemplate   = "/api/platformhub/certificates/{id}/replace"
)

// PlatformHubCertificatesQuery represents the query parameters for listing
// Platform Hub certificates. The server returns either active certificates
// (Archived is false) or archived certificates (Archived is true), not both.
type PlatformHubCertificatesQuery struct {
	Archived    bool     `uri:"archived,omitempty"`
	FirstResult string   `uri:"firstResult,omitempty"`
	IDs         []string `uri:"ids,omitempty"`
	OrderBy     string   `uri:"orderBy,omitempty"`
	PartialName string   `uri:"partialName,omitempty"`
	Search      string   `uri:"search,omitempty"`
	Skip        int      `uri:"skip,omitempty"`
	Take        int      `uri:"take,omitempty"`
}

// Add creates a new Platform Hub certificate.
func Add(client newclient.Client, certificate *PlatformHubCertificate) (*PlatformHubCertificate, error) {
	if certificate == nil {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("certificate")
	}

	if err := certificate.Validate(); err != nil {
		return nil, internal.CreateValidationFailureError("Add", err)
	}

	path, err := client.URITemplateCache().Expand(template, map[string]any{})
	if err != nil {
		return nil, err
	}

	return newclient.Post[PlatformHubCertificate](client.HttpSession(), path, certificate)
}

// GetByID returns the Platform Hub certificate that matches the input ID.
func GetByID(client newclient.Client, id string) (*PlatformHubCertificate, error) {
	if id == "" {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("id")
	}

	path, err := client.URITemplateCache().Expand(template, map[string]any{"id": id})
	if err != nil {
		return nil, err
	}

	return newclient.Get[PlatformHubCertificate](client.HttpSession(), path)
}

// List returns a page of Platform Hub certificates that match the query.
func List(client newclient.Client, query PlatformHubCertificatesQuery) (*resources.Resources[*PlatformHubCertificate], error) {
	path, err := client.URITemplateCache().Expand(template, query)
	if err != nil {
		return nil, err
	}

	return newclient.Get[resources.Resources[*PlatformHubCertificate]](client.HttpSession(), path)
}

// Update modifies the name, slug and notes of a Platform Hub certificate.
// The server ignores all other fields. An empty slug keeps the existing slug.
func Update(client newclient.Client, certificate *PlatformHubCertificate) (*PlatformHubCertificate, error) {
	if certificate == nil {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("certificate")
	}

	if certificate.GetID() == "" {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("certificate.ID")
	}

	if internal.IsEmpty(certificate.Name) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("certificate.Name")
	}

	path, err := client.URITemplateCache().Expand(template, map[string]any{"id": certificate.GetID()})
	if err != nil {
		return nil, err
	}

	return newclient.Put[PlatformHubCertificate](client.HttpSession(), path, certificate)
}

// Delete removes a Platform Hub certificate with the specified ID. The server
// only deletes archived certificates. If the certificate was replaced, the
// server restores the most recent certificate it replaced instead of deleting
// it.
func Delete(client newclient.Client, id string) error {
	if id == "" {
		return internal.CreateRequiredParameterIsEmptyOrNilError("id")
	}

	path, err := client.URITemplateCache().Expand(template, map[string]any{"id": id})
	if err != nil {
		return err
	}

	return newclient.Delete(client.HttpSession(), path)
}

// Archive archives a Platform Hub certificate with the specified ID.
func Archive(client newclient.Client, id string) error {
	return postAction(client, archiveTemplate, id)
}

// Unarchive restores an archived Platform Hub certificate with the specified ID.
func Unarchive(client newclient.Client, id string) error {
	return postAction(client, unarchiveTemplate, id)
}

// Replace replaces the certificate data of a Platform Hub certificate. The
// certificate keeps its ID and slug. The server stores the previous
// certificate data as a new archived certificate (ReplacedBy is set to the
// ID of the certificate) and returns that archived certificate.
func Replace(client newclient.Client, id string, replacement *certificates.ReplacementCertificate) (*PlatformHubCertificate, error) {
	if id == "" {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("id")
	}

	if replacement == nil || internal.IsEmpty(replacement.CertificateData) {
		return nil, internal.CreateRequiredParameterIsEmptyOrNilError("replacement.CertificateData")
	}

	path, err := client.URITemplateCache().Expand(replaceTemplate, map[string]any{"id": id})
	if err != nil {
		return nil, err
	}

	return newclient.Post[PlatformHubCertificate](client.HttpSession(), path, replacement)
}

func postAction(client newclient.Client, actionTemplate string, id string) error {
	if id == "" {
		return internal.CreateRequiredParameterIsEmptyOrNilError("id")
	}

	path, err := client.URITemplateCache().Expand(actionTemplate, map[string]any{"id": id})
	if err != nil {
		return err
	}

	_, err = newclient.Post[struct{}](client.HttpSession(), path, nil)
	return err
}
