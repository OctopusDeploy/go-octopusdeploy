package platformhubprocesstemplates

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	client := newTestClient(t, &requests, processTemplateResponse)

	created, err := Add(client, ProcessTemplateDraft{
		GitRef:            "refs/heads/main",
		Name:              "Deploy web",
		Description:       "Deploys the web app",
		StarterTemplateID: "kubernetes",
	}, "Create template")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPost, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/processtemplates", requests[0].URI)
	assert.JSONEq(t, `{
	  "GitRef": "refs/heads/main",
	  "Name": "Deploy web",
	  "Description": "Deploys the web app",
	  "ChangeDescription": "Create template",
	  "StarterTemplateId": "kubernetes"
	}`, requests[0].Body)
	assert.Equal(t, "deploy-web", created.Slug)
}

func TestAddOmitsOptionalFields(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, processTemplateResponse)

	_, err := Add(client, ProcessTemplateDraft{GitRef: "main", Name: "Deploy web"}, "")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, "/api/platformhub/main/processtemplates", requests[0].URI)
	assert.JSONEq(t, `{"GitRef":"main","Name":"Deploy web"}`, requests[0].Body)
}

func TestAddInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := Add(client, ProcessTemplateDraft{Name: "Deploy web"}, "")
	assert.ErrorContains(t, err, "GitRef")

	_, err = Add(client, ProcessTemplateDraft{GitRef: "main", Name: " "}, "")
	assert.ErrorContains(t, err, "Name")
}

func TestGetBySlug(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, processTemplateResponse)

	processTemplate, err := GetBySlug(client, "refs/heads/main", "deploy-web")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/processtemplates/deploy-web", requests[0].URI)
	assert.Equal(t, "Deploy web", processTemplate.Name)
	require.Len(t, processTemplate.Steps, 1)
}

func TestGetBySlugInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := GetBySlug(client, "", "deploy-web")
	assert.Error(t, err)

	_, err = GetBySlug(client, "main", "")
	assert.Error(t, err)
}

func TestList(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{"ProcessTemplates":[`+processTemplateResponse+`],"TotalResults":11,"ItemsPerPage":1}`)

	result, err := List(client, ProcessTemplatesQuery{GitRef: "refs/heads/main", Skip: 10, Take: 1})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/processtemplates?skip=10&take=1", requests[0].URI)
	assert.Equal(t, 11, result.TotalResults)
	assert.Equal(t, 1, result.ItemsPerPage)
	require.Len(t, result.ProcessTemplates, 1)
	assert.Equal(t, "deploy-web", result.ProcessTemplates[0].Slug)
}

func TestListWithoutPaging(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{"ProcessTemplates":[],"TotalResults":0,"ItemsPerPage":30}`)

	_, err := List(client, ProcessTemplatesQuery{GitRef: "main"})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, "/api/platformhub/main/processtemplates", requests[0].URI)
}

func TestUpdate(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, processTemplateResponse)

	processTemplate := &ProcessTemplate{GitRef: "refs/heads/main", Slug: "deploy-web", Name: "Deploy web"}
	updated, err := Update(client, processTemplate, "Update template")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPut, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/processtemplates/deploy-web", requests[0].URI)
	assert.JSONEq(t, `{
	  "Slug": "deploy-web",
	  "GitRef": "refs/heads/main",
	  "Name": "Deploy web",
	  "Steps": [],
	  "Parameters": [],
	  "ChangeDescription": "Update template"
	}`, requests[0].Body)
	assert.Len(t, updated.Parameters, 2)
}

func TestUpdateInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := Update(client, nil, "")
	assert.Error(t, err)

	_, err = Update(client, &ProcessTemplate{Slug: "s", Name: "n"}, "")
	assert.ErrorContains(t, err, "GitRef")

	_, err = Update(client, &ProcessTemplate{GitRef: "main", Name: "n"}, "")
	assert.ErrorContains(t, err, "Slug")

	_, err = Update(client, &ProcessTemplate{GitRef: "main", Slug: "s"}, "")
	assert.ErrorContains(t, err, "Name")
}

func TestDelete(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{}`)

	require.NoError(t, Delete(client, "refs/heads/main", "deploy-web", DeleteOptions{}))
	require.NoError(t, Delete(client, "main", "deploy-web", DeleteOptions{ChangeDescription: "Remove template", DeleteAllVersions: true}))

	require.Len(t, requests, 2)
	assert.Equal(t, http.MethodDelete, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/processtemplates/deploy-web", requests[0].URI)
	assert.Empty(t, requests[0].Body)
	assert.Equal(t, http.MethodDelete, requests[1].Method)
	assert.Equal(t, "/api/platformhub/main/processtemplates/deploy-web?changeDescription=Remove%20template&deleteAllVersions=true", requests[1].URI)
}

func TestDeleteInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	assert.Error(t, Delete(client, "", "deploy-web", DeleteOptions{}))
	assert.Error(t, Delete(client, "main", "", DeleteOptions{}))
}

const processTemplateVersionResponse = `{
  "Id": "ProcessTemplateVersions-7",
  "Name": "Deploy web",
  "Slug": "deploy-web",
  "GitRef": "refs/heads/main",
  "GitCommit": "0f6c2b1d9a8e7f6c5b4a39281706f5e4d3c2b1a0",
  "Version": "1.0.0",
  "Steps": [],
  "Parameters": [],
  "Icon": null,
  "PublishedDate": "2026-12-03T01:02:03+00:00",
  "IsPreRelease": false
}`

func TestCreateVersion(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, processTemplateVersionResponse)

	version, err := CreateVersion(client, VersionDraft{GitRef: "refs/heads/main", Slug: "deploy-web", Version: "1.0.0"})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPost, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/processtemplates/deploy-web/versions", requests[0].URI)
	assert.JSONEq(t, `{"Slug":"deploy-web","GitRef":"refs/heads/main","Version":"1.0.0","IsPreRelease":false}`, requests[0].Body)
	assert.Equal(t, "ProcessTemplateVersions-7", version.ID)
	assert.Equal(t, "1.0.0", version.Version)
}

func TestCreateVersionInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := CreateVersion(client, VersionDraft{Slug: "s", Version: "1.0.0"})
	assert.ErrorContains(t, err, "GitRef")

	_, err = CreateVersion(client, VersionDraft{GitRef: "main", Version: "1.0.0"})
	assert.ErrorContains(t, err, "Slug")

	_, err = CreateVersion(client, VersionDraft{GitRef: "main", Slug: "s"})
	assert.ErrorContains(t, err, "Version")
}

func TestListVersions(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `[`+processTemplateVersionResponse+`]`)

	from := time.Date(2026, 1, 2, 13, 4, 5, 0, time.FixedZone("ACDT", 37800))
	to := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	versions, err := ListVersions(client, VersionsQuery{
		Slug:              "deploy-web",
		Skip:              5,
		Take:              10,
		FromPublishedDate: &from,
		ToPublishedDate:   &to,
		VersionMask:       "1.X",
	})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/processtemplates/deploy-web/versions?skip=5&take=10&fromPublishedDate=2026-01-02T02%3A34%3A05Z&toPublishedDate=2026-12-31T00%3A00%3A00Z&versionMask=1.X", requests[0].URI)
	require.Len(t, versions, 1)
	assert.Equal(t, "1.0.0", versions[0].Version)
}

func TestListVersionsWithoutFilters(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `[]`)

	versions, err := ListVersions(client, VersionsQuery{Slug: "deploy-web"})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, "/api/platformhub/processtemplates/deploy-web/versions", requests[0].URI)
	assert.Empty(t, versions)
}

func TestGetPublishedVersion(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{"ProcessTemplate":`+processTemplateResponse+`,"ProcessTemplateVersion":"1.2.3"}`)

	published, err := GetPublishedVersion(client, "deploy-web", "1.2.X")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/processtemplates/deploy-web/1.2.X", requests[0].URI)
	assert.Equal(t, "1.2.3", published.ProcessTemplateVersion)
	require.NotNil(t, published.ProcessTemplate)
	assert.Equal(t, "deploy-web", published.ProcessTemplate.Slug)
}

func TestGetPublishedVersionInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := GetPublishedVersion(client, "", "1.X")
	assert.Error(t, err)

	_, err = GetPublishedVersion(client, "deploy-web", "")
	assert.Error(t, err)
}

func TestGetSharingConfiguration(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{"IndividuallySharedSpaceIds":["Spaces-1","Spaces-2"],"SharedToAllSpaces":false}`)

	sharing, err := GetSharingConfiguration(client, "deploy-web")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/processtemplates/deploy-web/share", requests[0].URI)
	assert.Equal(t, []string{"Spaces-1", "Spaces-2"}, sharing.IndividuallySharedSpaceIDs)
	assert.False(t, sharing.SharedToAllSpaces)
}

func TestShareWithSpaces(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{"IndividuallySharedSpaceIds":["Spaces-2"],"IndividuallyUnsharedSpaceIds":["Spaces-1"],"SharedToAllSpaces":false}`)

	result, err := ShareWithSpaces(client, Share{GitRef: "refs/heads/main", Slug: "deploy-web", IndividuallySharedSpaceIDs: []string{"Spaces-2"}})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPost, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/processtemplates/deploy-web/share", requests[0].URI)
	assert.JSONEq(t, `{"Slug":"deploy-web","GitRef":"refs/heads/main","IndividuallySharedSpaceIds":["Spaces-2"],"ShareToAllSpaces":false}`, requests[0].Body)
	assert.Equal(t, []string{"Spaces-2"}, result.IndividuallySharedSpaceIDs)
	assert.Equal(t, []string{"Spaces-1"}, result.IndividuallyUnsharedSpaceIDs)
}

func TestShareWithSpacesSendsEmptySpaceList(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{"IndividuallySharedSpaceIds":[],"IndividuallyUnsharedSpaceIds":[],"SharedToAllSpaces":true}`)

	result, err := ShareWithSpaces(client, Share{GitRef: "main", Slug: "deploy-web", ShareToAllSpaces: true})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.JSONEq(t, `{"Slug":"deploy-web","GitRef":"main","IndividuallySharedSpaceIds":[],"ShareToAllSpaces":true}`, requests[0].Body)
	assert.True(t, result.SharedToAllSpaces)
}

func TestShareWithSpacesInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := ShareWithSpaces(client, Share{Slug: "deploy-web"})
	assert.ErrorContains(t, err, "GitRef")

	_, err = ShareWithSpaces(client, Share{GitRef: "main"})
	assert.ErrorContains(t, err, "Slug")
}
