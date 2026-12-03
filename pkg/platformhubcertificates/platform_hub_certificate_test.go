package platformhubcertificates

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/kinbiko/jsonassert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
)

// Response captured from POST /api/platformhub/certificates on Octopus Server 2026.4.
const serverCertificateResponse = `{
  "Id": "Certificates-151",
  "Slug": "probe-cert",
  "Name": "probe-cert",
  "Notes": "n1",
  "CertificateData": {"HasValue": true, "NewValue": null, "Hint": null},
  "Password": {"HasValue": true, "NewValue": null, "Hint": null},
  "CertificateDataFormat": "Pkcs12",
  "Archived": null,
  "ReplacedBy": null,
  "SubjectDistinguishedName": "O=Probe,CN=probe-a.example.com",
  "SubjectCommonName": "probe-a.example.com",
  "SubjectOrganization": "Probe",
  "IssuerDistinguishedName": "O=Probe,CN=probe-a.example.com",
  "IssuerCommonName": "probe-a.example.com",
  "IssuerOrganization": "Probe",
  "SelfSigned": true,
  "Thumbprint": "900FD44C455419C3DC5974DFEA2B61320FE182BD",
  "NotAfter": "2027-12-03T02:32:23.000+00:00",
  "NotBefore": "2026-12-03T02:32:23.000+00:00",
  "IsExpired": false,
  "HasPrivateKey": true,
  "Version": 3,
  "SerialNumber": "533278F2E0C1B54E81139A0D17C7B3E2ABD755FA",
  "SignatureAlgorithmName": "SHA-256withRSA",
  "SubjectAlternativeNames": ["probe-a.example.com"],
  "CertificateChain": [],
  "LastModifiedOn": "2026-12-03T02:32:29.887+00:00",
  "LastModifiedBy": "admin",
  "Links": {}
}`

func TestPlatformHubCertificateNew(t *testing.T) {
	name := internal.GetRandomName()
	certificateData := core.NewSensitiveValue("MIIC...")
	password := core.NewSensitiveValue("secret")

	certificate := NewPlatformHubCertificate(name, certificateData, password)
	require.NotNil(t, certificate)
	require.NoError(t, certificate.Validate())
	require.Equal(t, name, certificate.GetName())
	require.Equal(t, certificateData, certificate.CertificateData)
	require.Equal(t, password, certificate.Password)
	require.Empty(t, certificate.GetID())
	require.NotNil(t, certificate.GetLinks())

	certificate.SetName("renamed")
	require.Equal(t, "renamed", certificate.GetName())
}

func TestPlatformHubCertificateValidate(t *testing.T) {
	certificateData := core.NewSensitiveValue("MIIC...")

	testCases := []struct {
		TestName        string
		IsError         bool
		Name            string
		CertificateData *core.SensitiveValue
	}{
		{"Valid", false, internal.GetRandomName(), certificateData},
		{"EmptyName", true, "", certificateData},
		{"WhitespaceName", true, " ", certificateData},
		{"NilCertificateData", true, internal.GetRandomName(), nil},
	}
	for _, tc := range testCases {
		t.Run(tc.TestName, func(t *testing.T) {
			certificate := NewPlatformHubCertificate(tc.Name, tc.CertificateData, nil)
			if tc.IsError {
				require.Error(t, certificate.Validate())
			} else {
				require.NoError(t, certificate.Validate())
			}
		})
	}
}

func TestPlatformHubCertificateMarshalJSON(t *testing.T) {
	name := internal.GetRandomName()
	certificateData := core.NewSensitiveValue("MIIC...")
	password := core.NewSensitiveValue("secret")

	certificateDataAsJSON, err := json.Marshal(certificateData)
	require.NoError(t, err)
	passwordAsJSON, err := json.Marshal(password)
	require.NoError(t, err)

	certificate := NewPlatformHubCertificate(name, certificateData, password)

	expectedJSON := fmt.Sprintf(`{
		"Name": "%s",
		"Notes": "",
		"CertificateData": %s,
		"Password": %s,
		"HasPrivateKey": false,
		"IsExpired": false,
		"SelfSigned": false
	}`, name, certificateDataAsJSON, passwordAsJSON)

	certificateAsJSON, err := json.Marshal(certificate)
	require.NoError(t, err)
	jsonassert.New(t).Assertf(expectedJSON, "%s", string(certificateAsJSON))
}

func TestPlatformHubCertificateUnmarshalJSON(t *testing.T) {
	var certificate PlatformHubCertificate
	require.NoError(t, json.Unmarshal([]byte(serverCertificateResponse), &certificate))

	require.Equal(t, "Certificates-151", certificate.GetID())
	require.Equal(t, "probe-cert", certificate.Slug)
	require.Equal(t, "probe-cert", certificate.Name)
	require.Equal(t, "n1", certificate.Notes)
	require.Equal(t, &core.SensitiveValue{HasValue: true}, certificate.CertificateData)
	require.Equal(t, &core.SensitiveValue{HasValue: true}, certificate.Password)
	require.Equal(t, "Pkcs12", certificate.CertificateDataFormat)
	require.Empty(t, certificate.Archived)
	require.Empty(t, certificate.ReplacedBy)
	require.Equal(t, "O=Probe,CN=probe-a.example.com", certificate.SubjectDistinguishedName)
	require.Equal(t, "probe-a.example.com", certificate.SubjectCommonName)
	require.Equal(t, "Probe", certificate.SubjectOrganization)
	require.Equal(t, "O=Probe,CN=probe-a.example.com", certificate.IssuerDistinguishedName)
	require.Equal(t, "probe-a.example.com", certificate.IssuerCommonName)
	require.Equal(t, "Probe", certificate.IssuerOrganization)
	require.True(t, certificate.SelfSigned)
	require.Equal(t, "900FD44C455419C3DC5974DFEA2B61320FE182BD", certificate.Thumbprint)
	require.Equal(t, "2027-12-03T02:32:23.000+00:00", certificate.NotAfter)
	require.Equal(t, "2026-12-03T02:32:23.000+00:00", certificate.NotBefore)
	require.False(t, certificate.IsExpired)
	require.True(t, certificate.HasPrivateKey)
	require.Equal(t, 3, certificate.Version)
	require.Equal(t, "533278F2E0C1B54E81139A0D17C7B3E2ABD755FA", certificate.SerialNumber)
	require.Equal(t, "SHA-256withRSA", certificate.SignatureAlgorithmName)
	require.Equal(t, []string{"probe-a.example.com"}, certificate.SubjectAlternativeNames)
	require.Equal(t, "admin", certificate.GetModifiedBy())
	require.NotNil(t, certificate.GetModifiedOn())
	require.NoError(t, certificate.Validate())
}
