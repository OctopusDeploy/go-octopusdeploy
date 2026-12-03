package platformhubcertificates

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/certificates"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
)

type recordedRequest struct {
	Method string
	URI    string
	Body   string
}

// newTestClient returns a client pointed at a server that records each request
// and replies with the given payload.
func newTestClient(t *testing.T, requests *[]recordedRequest, payload string) newclient.Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*requests = append(*requests, recordedRequest{Method: r.Method, URI: r.URL.RequestURI(), Body: string(body)})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(payload))
	}))
	t.Cleanup(server.Close)

	baseURL, err := url.Parse(server.URL + "/")
	require.NoError(t, err)

	return newclient.NewClient(&newclient.HttpSession{HttpClient: server.Client(), BaseURL: baseURL})
}

func TestAdd(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, serverCertificateResponse)

	certificate := NewPlatformHubCertificate("probe-cert", core.NewSensitiveValue("MIIC..."), core.NewSensitiveValue("secret"))
	certificate.Notes = "n1"

	created, err := Add(client, certificate)
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPost, requests[0].Method)
	assert.Equal(t, "/api/platformhub/certificates", requests[0].URI)

	var body map[string]any
	require.NoError(t, json.Unmarshal([]byte(requests[0].Body), &body))
	assert.Equal(t, "probe-cert", body["Name"])
	assert.Equal(t, "n1", body["Notes"])
	assert.Equal(t, map[string]any{"HasValue": true, "NewValue": "MIIC...", "Hint": nil}, body["CertificateData"])
	assert.Equal(t, map[string]any{"HasValue": true, "NewValue": "secret", "Hint": nil}, body["Password"])

	assert.Equal(t, "Certificates-151", created.GetID())
	assert.Equal(t, "900FD44C455419C3DC5974DFEA2B61320FE182BD", created.Thumbprint)
}

func TestAddInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	created, err := Add(client, nil)
	require.Error(t, err)
	require.Nil(t, created)

	created, err = Add(client, NewPlatformHubCertificate("", core.NewSensitiveValue("MIIC..."), nil))
	require.Error(t, err)
	require.Nil(t, created)

	created, err = Add(client, NewPlatformHubCertificate("name", nil, nil))
	require.Error(t, err)
	require.Nil(t, created)
}

func TestGetByID(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, serverCertificateResponse)

	certificate, err := GetByID(client, "Certificates-151")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/certificates/Certificates-151", requests[0].URI)
	assert.Equal(t, "Certificates-151", certificate.GetID())

	_, err = GetByID(client, "")
	require.Error(t, err)
}

func TestList(t *testing.T) {
	payload := `{
		"ItemType": "PlatformHubCertificate",
		"TotalResults": 1,
		"ItemsPerPage": 1,
		"NumberOfPages": 1,
		"LastPageNumber": 0,
		"Items": [` + serverCertificateResponse + `]
	}`

	var requests []recordedRequest
	client := newTestClient(t, &requests, payload)

	result, err := List(client, PlatformHubCertificatesQuery{
		Archived:    true,
		IDs:         []string{"Certificates-1", "Certificates-2"},
		OrderBy:     "Name",
		PartialName: "probe",
		Search:      "example",
		Skip:        1,
		Take:        1,
	})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, "/api/platformhub/certificates?skip=1&take=1&search=example&archived=true&partialName=probe&ids=Certificates-1%2CCertificates-2&orderBy=Name", requests[0].URI)

	assert.Equal(t, 1, result.TotalResults)
	assert.Equal(t, "PlatformHubCertificate", result.ItemType)
	require.Len(t, result.Items, 1)
	assert.Equal(t, "Certificates-151", result.Items[0].GetID())
}

func TestListWithoutQuery(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{"ItemType":"PlatformHubCertificate","TotalResults":0,"ItemsPerPage":30,"Items":[]}`)

	result, err := List(client, PlatformHubCertificatesQuery{})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, "/api/platformhub/certificates", requests[0].URI)
	assert.Empty(t, result.Items)
}

func TestUpdate(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, serverCertificateResponse)

	certificate := NewPlatformHubCertificate("probe-cert", &core.SensitiveValue{HasValue: true}, nil)
	certificate.ID = "Certificates-151"

	updated, err := Update(client, certificate)
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPut, requests[0].Method)
	assert.Equal(t, "/api/platformhub/certificates/Certificates-151", requests[0].URI)

	// an empty Notes value is sent so that the server clears existing notes
	var body map[string]any
	require.NoError(t, json.Unmarshal([]byte(requests[0].Body), &body))
	assert.Equal(t, "", body["Notes"])
	assert.NotContains(t, body, "Slug")

	assert.Equal(t, "n1", updated.Notes)
}

func TestUpdateInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	updated, err := Update(client, nil)
	require.Error(t, err)
	require.Nil(t, updated)

	certificate := NewPlatformHubCertificate("probe-cert", nil, nil)
	updated, err = Update(client, certificate)
	require.Error(t, err)
	require.Nil(t, updated)

	certificate.ID = "Certificates-1"
	certificate.Name = " "
	updated, err = Update(client, certificate)
	require.Error(t, err)
	require.Nil(t, updated)
}

func TestDelete(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{}`)

	require.NoError(t, Delete(client, "Certificates-1"))

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodDelete, requests[0].Method)
	assert.Equal(t, "/api/platformhub/certificates/Certificates-1", requests[0].URI)

	require.Error(t, Delete(client, ""))
}

func TestArchiveAndUnarchive(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{}`)

	require.NoError(t, Archive(client, "Certificates-1"))
	require.NoError(t, Unarchive(client, "Certificates-1"))

	require.Len(t, requests, 2)
	assert.Equal(t, recordedRequest{Method: http.MethodPost, URI: "/api/platformhub/certificates/Certificates-1/archive"}, requests[0])
	assert.Equal(t, recordedRequest{Method: http.MethodPost, URI: "/api/platformhub/certificates/Certificates-1/unarchive"}, requests[1])

	require.Error(t, Archive(client, ""))
	require.Error(t, Unarchive(client, ""))
}

func TestReplace(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, serverCertificateResponse)

	replaced, err := Replace(client, "Certificates-151", certificates.NewReplacementCertificate("MIIC...", "secret"))
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPost, requests[0].Method)
	assert.Equal(t, "/api/platformhub/certificates/Certificates-151/replace", requests[0].URI)
	assert.JSONEq(t, `{"CertificateData":"MIIC...","Password":"secret"}`, requests[0].Body)
	assert.Equal(t, "Certificates-151", replaced.GetID())
}

func TestReplaceInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	replaced, err := Replace(client, "", certificates.NewReplacementCertificate("MIIC...", ""))
	require.Error(t, err)
	require.Nil(t, replaced)

	replaced, err = Replace(client, "Certificates-1", nil)
	require.Error(t, err)
	require.Nil(t, replaced)

	replaced, err = Replace(client, "Certificates-1", certificates.NewReplacementCertificate("", ""))
	require.Error(t, err)
	require.Nil(t, replaced)
}
