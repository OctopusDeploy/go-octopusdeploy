package platformhubcertificates

import (
	"github.com/go-playground/validator/v10"
	"github.com/go-playground/validator/v10/non-standard/validators"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/resources"
)

// PlatformHubCertificate represents a Platform Hub certificate.
//
// Only Name, Slug and Notes can be changed after a certificate is created.
// Use Replace to change the certificate data.
type PlatformHubCertificate struct {
	Archived                 string               `json:"Archived,omitempty"`
	CertificateData          *core.SensitiveValue `json:"CertificateData,omitempty" validate:"required"`
	CertificateDataFormat    string               `json:"CertificateDataFormat,omitempty"`
	HasPrivateKey            bool                 `json:"HasPrivateKey"`
	IsExpired                bool                 `json:"IsExpired"`
	IssuerCommonName         string               `json:"IssuerCommonName,omitempty"`
	IssuerDistinguishedName  string               `json:"IssuerDistinguishedName,omitempty"`
	IssuerOrganization       string               `json:"IssuerOrganization,omitempty"`
	Name                     string               `json:"Name" validate:"required,notblank"`
	NotAfter                 string               `json:"NotAfter,omitempty"`
	NotBefore                string               `json:"NotBefore,omitempty"`
	Notes                    string               `json:"Notes"`
	Password                 *core.SensitiveValue `json:"Password,omitempty"`
	ReplacedBy               string               `json:"ReplacedBy,omitempty"`
	SelfSigned               bool                 `json:"SelfSigned"`
	SerialNumber             string               `json:"SerialNumber,omitempty"`
	SignatureAlgorithmName   string               `json:"SignatureAlgorithmName,omitempty"`
	Slug                     string               `json:"Slug,omitempty"`
	SubjectAlternativeNames  []string             `json:"SubjectAlternativeNames,omitempty"`
	SubjectCommonName        string               `json:"SubjectCommonName,omitempty"`
	SubjectDistinguishedName string               `json:"SubjectDistinguishedName,omitempty"`
	SubjectOrganization      string               `json:"SubjectOrganization,omitempty"`
	Thumbprint               string               `json:"Thumbprint,omitempty"`
	Version                  int                  `json:"Version,omitempty"`

	resources.Resource
}

// NewPlatformHubCertificate initializes a Platform Hub certificate with a
// name, base64-encoded certificate data and an optional password.
func NewPlatformHubCertificate(name string, certificateData *core.SensitiveValue, password *core.SensitiveValue) *PlatformHubCertificate {
	return &PlatformHubCertificate{
		CertificateData: certificateData,
		Name:            name,
		Password:        password,
		Resource:        *resources.NewResource(),
	}
}

// GetName returns the name of the certificate.
func (c *PlatformHubCertificate) GetName() string {
	return c.Name
}

// SetName sets the name of the certificate.
func (c *PlatformHubCertificate) SetName(name string) {
	c.Name = name
}

// Validate checks the state of the certificate and returns an error if invalid.
func (c *PlatformHubCertificate) Validate() error {
	v := validator.New()
	err := v.RegisterValidation("notblank", validators.NotBlank)
	if err != nil {
		return err
	}
	return v.Struct(c)
}

var (
	_ resources.IHasName  = &PlatformHubCertificate{}
	_ resources.IResource = &PlatformHubCertificate{}
)
