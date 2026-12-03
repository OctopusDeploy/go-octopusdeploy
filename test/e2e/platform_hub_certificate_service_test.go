package e2e

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/certificates"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubcertificates"
)

// generateSelfSignedPEM returns a base64-encoded PEM bundle that holds a new
// self-signed certificate and its private key.
func generateSelfSignedPEM(t *testing.T, commonName string) string {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	serialNumber, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	require.NoError(t, err)

	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject:      pkix.Name{CommonName: commonName, Organization: []string{"Octopus Deploy"}},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		DNSNames:     []string{commonName},
	}

	der, err := x509.CreateCertificate(rand.Reader, &template, &template, &key.PublicKey, key)
	require.NoError(t, err)

	bundle := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	bundle = append(bundle, pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})...)

	return base64.StdEncoding.EncodeToString(bundle)
}

// deleteTestPlatformHubCertificate archives and deletes a certificate. The
// server restores the most recent replaced certificate when a replaced
// certificate is deleted, so delete until the certificate is gone.
func deleteTestPlatformHubCertificate(t *testing.T, client newclient.Client, id string) {
	for range 5 {
		certificate, err := platformhubcertificates.GetByID(client, id)
		if err != nil {
			return
		}

		if certificate.Archived == "" {
			require.NoError(t, platformhubcertificates.Archive(client, id))
		}

		require.NoError(t, platformhubcertificates.Delete(client, id))
	}

	require.Fail(t, "certificate was not deleted", id)
}

func TestPlatformHubCertificateServiceCRUD(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	pfx := testCertificates[1]
	name := internal.GetRandomName()

	certificate := platformhubcertificates.NewPlatformHubCertificate(name, core.NewSensitiveValue(pfx.Data), core.NewSensitiveValue(pfx.Password))
	certificate.Notes = "Created by go-octopusdeploy (OK to delete)"

	created, err := platformhubcertificates.Add(client, certificate)
	require.NoError(t, err)
	require.NotNil(t, created)
	require.NotEmpty(t, created.GetID())
	defer deleteTestPlatformHubCertificate(t, client, created.GetID())

	assert.Equal(t, name, created.Name)
	assert.NotEmpty(t, created.Slug)
	assert.Equal(t, certificate.Notes, created.Notes)
	assert.Equal(t, pfx.Thumbprint, created.Thumbprint)
	assert.Equal(t, "Pkcs12", created.CertificateDataFormat)
	assert.True(t, created.HasPrivateKey)
	assert.Empty(t, created.Archived)
	assertSensitiveValueSet(t, created.CertificateData)
	assertSensitiveValueSet(t, created.Password)

	fetched, err := platformhubcertificates.GetByID(client, created.GetID())
	require.NoError(t, err)
	assert.Equal(t, created.GetID(), fetched.GetID())
	assert.Equal(t, created.Thumbprint, fetched.Thumbprint)
	assert.Equal(t, created.SubjectDistinguishedName, fetched.SubjectDistinguishedName)

	// update the name and slug, and clear the notes
	updatedName := internal.GetRandomName()
	updatedSlug := "go-client-" + strings.ToLower(created.GetID())
	fetched.Name = updatedName
	fetched.Slug = updatedSlug
	fetched.Notes = ""

	updated, err := platformhubcertificates.Update(client, fetched)
	require.NoError(t, err)
	assert.Equal(t, created.GetID(), updated.GetID())
	assert.Equal(t, updatedName, updated.Name)
	assert.Equal(t, updatedSlug, updated.Slug)
	assert.Empty(t, updated.Notes)
	assert.Equal(t, created.Thumbprint, updated.Thumbprint)

	listed, err := platformhubcertificates.List(client, platformhubcertificates.PlatformHubCertificatesQuery{PartialName: updatedName})
	require.NoError(t, err)
	require.Len(t, listed.Items, 1)
	assert.Equal(t, created.GetID(), listed.Items[0].GetID())

	listedByID, err := platformhubcertificates.List(client, platformhubcertificates.PlatformHubCertificatesQuery{IDs: []string{created.GetID()}})
	require.NoError(t, err)
	require.Len(t, listedByID.Items, 1)

	// archive
	require.NoError(t, platformhubcertificates.Archive(client, created.GetID()))

	archived, err := platformhubcertificates.GetByID(client, created.GetID())
	require.NoError(t, err)
	assert.NotEmpty(t, archived.Archived)

	active, err := platformhubcertificates.List(client, platformhubcertificates.PlatformHubCertificatesQuery{IDs: []string{created.GetID()}})
	require.NoError(t, err)
	assert.Empty(t, active.Items)

	archivedList, err := platformhubcertificates.List(client, platformhubcertificates.PlatformHubCertificatesQuery{IDs: []string{created.GetID()}, Archived: true})
	require.NoError(t, err)
	require.Len(t, archivedList.Items, 1)

	// unarchive
	require.NoError(t, platformhubcertificates.Unarchive(client, created.GetID()))

	unarchived, err := platformhubcertificates.GetByID(client, created.GetID())
	require.NoError(t, err)
	assert.Empty(t, unarchived.Archived)

	// replace
	commonName := getShortRandomName() + ".example.com"
	replacement := certificates.NewReplacementCertificate(generateSelfSignedPEM(t, commonName), "")

	previous, err := platformhubcertificates.Replace(client, created.GetID(), replacement)
	require.NoError(t, err)
	assert.NotEqual(t, created.GetID(), previous.GetID())
	assert.Equal(t, created.GetID(), previous.ReplacedBy)
	assert.NotEmpty(t, previous.Archived)
	assert.Equal(t, created.Thumbprint, previous.Thumbprint)

	replaced, err := platformhubcertificates.GetByID(client, created.GetID())
	require.NoError(t, err)
	assert.Equal(t, updatedSlug, replaced.Slug)
	assert.Equal(t, commonName, replaced.SubjectCommonName)
	assert.Equal(t, "Pem", replaced.CertificateDataFormat)
	assert.True(t, replaced.HasPrivateKey)
	assert.NotEqual(t, created.Thumbprint, replaced.Thumbprint)
	assert.Empty(t, replaced.Archived)

	// the server only deletes archived certificates
	assert.Error(t, platformhubcertificates.Delete(client, created.GetID()))
}

func TestPlatformHubCertificateServiceAddInvalidPassword(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	pfx := testCertificates[1]
	certificate := platformhubcertificates.NewPlatformHubCertificate(internal.GetRandomName(), core.NewSensitiveValue(pfx.Data), core.NewSensitiveValue("wrong-password"))

	created, err := platformhubcertificates.Add(client, certificate)
	assert.Error(t, err)
	assert.Nil(t, created)
}
