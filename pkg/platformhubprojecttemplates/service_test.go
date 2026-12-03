package platformhubprojecttemplates

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprocesstemplates"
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

// projectTemplateResponse is shaped like the server's ProjectTemplateResource.
const projectTemplateResponse = `{
  "Id": "refs/heads/main|web-service",
  "Name": "Web service",
  "GitRef": "refs/heads/main",
  "Slug": "web-service",
  "Description": "A web service",
  "Icon": { "Id": "globe", "Color": "#3CA4F3" },
  "TenantedDeploymentMode": "TenantedOrUntenanted",
  "ManagedTemplateResources": ["ChannelsAndLifecycles"],
  "Persistence": "Git",
  "Lifecycle": "default-lifecycle"
}`

func TestAdd(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, projectTemplateResponse)

	useManaged := false
	created, err := Add(client, ProjectTemplateDraft{
		GitRef:                          "refs/heads/main",
		Name:                            "Web service",
		Description:                     "A web service",
		Icon:                            &platformhubprocesstemplates.Icon{ID: "globe", Color: "#3CA4F3"},
		UseManagedChannelsAndLifecycles: &useManaged,
	}, "Create template")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPost, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/projecttemplates", requests[0].URI)
	assert.JSONEq(t, `{
	  "GitRef": "refs/heads/main",
	  "Name": "Web service",
	  "Description": "A web service",
	  "Icon": { "Id": "globe", "Color": "#3CA4F3" },
	  "ChangeDescription": "Create template",
	  "UseManagedChannelsAndLifecycles": false
	}`, requests[0].Body)

	assert.Equal(t, "refs/heads/main|web-service", created.ID)
	assert.Equal(t, "web-service", created.Slug)
	assert.Equal(t, core.TenantedDeploymentMode("TenantedOrUntenanted"), created.TenantedDeploymentMode)
	assert.Equal(t, []string{ManagedTemplateResourceChannelsAndLifecycles}, created.ManagedTemplateResources)
	assert.Equal(t, "Git", created.Persistence)
	assert.Equal(t, "default-lifecycle", created.Lifecycle)
	assert.Equal(t, &platformhubprocesstemplates.Icon{ID: "globe", Color: "#3CA4F3"}, created.Icon)
}

func TestAddOmitsOptionalFields(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, projectTemplateResponse)

	_, err := Add(client, ProjectTemplateDraft{GitRef: "main", Name: "Web service", StarterTemplateID: "release-orchestration"}, "")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.JSONEq(t, `{"GitRef":"main","Name":"Web service","StarterTemplateId":"release-orchestration"}`, requests[0].Body)
}

func TestAddInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := Add(client, ProjectTemplateDraft{Name: "Web service"}, "")
	assert.ErrorContains(t, err, "GitRef")

	_, err = Add(client, ProjectTemplateDraft{GitRef: "main"}, "")
	assert.ErrorContains(t, err, "Name")
}

func TestGetBySlug(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, projectTemplateResponse)

	projectTemplate, err := GetBySlug(client, "refs/heads/main", "web-service")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/projecttemplates/web-service", requests[0].URI)
	assert.Equal(t, "Web service", projectTemplate.Name)
}

func TestGetBySlugInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := GetBySlug(client, "", "web-service")
	assert.Error(t, err)

	_, err = GetBySlug(client, "main", "")
	assert.Error(t, err)
}

func TestList(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{
	  "ProjectTemplates": [
	    {
	      "Id": "refs/heads/main|web-service",
	      "Name": "Web service",
	      "GitRef": "refs/heads/main",
	      "Slug": "web-service",
	      "Description": null,
	      "Icon": null,
	      "Version": "1.0.0",
	      "PublishedDate": "2026-12-03T01:02:03+00:00",
	      "Usages": [
	        {
	          "Space": { "Id": "Spaces-1", "Name": "Default", "Icon": null },
	          "Project": { "Id": "Projects-1", "Name": "Shop", "Slug": "shop", "Icon": null },
	          "Version": "1.0.0"
	        }
	      ],
	      "IsShared": true,
	      "IsMissingFromGit": false
	    }
	  ],
	  "TotalResults": 3,
	  "ItemsPerPage": 1,
	  "TotalNoOfProjectTemplates": 3
	}`)

	result, err := List(client, ProjectTemplatesQuery{GitRef: "refs/heads/main", PartialName: "web", Skip: 2, Take: 1})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/projecttemplates?skip=2&take=1&partialName=web", requests[0].URI)
	assert.Equal(t, 3, result.TotalResults)
	assert.Equal(t, 3, result.TotalNoOfProjectTemplates)
	require.Len(t, result.ProjectTemplates, 1)

	summary := result.ProjectTemplates[0]
	assert.Equal(t, "web-service", summary.Slug)
	assert.Equal(t, "1.0.0", summary.Version)
	require.NotNil(t, summary.PublishedDate)
	assert.Equal(t, time.Date(2026, 12, 3, 1, 2, 3, 0, time.UTC), summary.PublishedDate.UTC())
	assert.True(t, summary.IsShared)
	require.Len(t, summary.Usages, 1)
	assert.Equal(t, "Spaces-1", summary.Usages[0].Space.ID)
	assert.Equal(t, "shop", summary.Usages[0].Project.Slug)
}

func TestListWithoutFilters(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{"ProjectTemplates":[],"TotalResults":0,"ItemsPerPage":30,"TotalNoOfProjectTemplates":0}`)

	_, err := List(client, ProjectTemplatesQuery{GitRef: "main"})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, "/api/platformhub/main/projecttemplates", requests[0].URI)
}

func TestUpdate(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, projectTemplateResponse)

	projectTemplate := &ProjectTemplate{
		ID:                       "ignored",
		GitRef:                   "refs/heads/main",
		Slug:                     "web-service",
		Name:                     "Web service",
		Description:              "A web service",
		TenantedDeploymentMode:   core.TenantedDeploymentMode("Tenanted"),
		Persistence:              "Git",
		Lifecycle:                "default-lifecycle",
		ManagedTemplateResources: []string{},
	}
	_, err := Update(client, projectTemplate, "Update template")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPut, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/projecttemplates/web-service", requests[0].URI)
	assert.JSONEq(t, `{
	  "Slug": "web-service",
	  "GitRef": "refs/heads/main",
	  "Name": "Web service",
	  "Description": "A web service",
	  "ChangeDescription": "Update template",
	  "TenantedDeploymentMode": "Tenanted",
	  "Persistence": "Git",
	  "Lifecycle": "default-lifecycle",
	  "ManagedTemplateResources": []
	}`, requests[0].Body)
}

func TestUpdateLeavesUnsetSettings(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, projectTemplateResponse)

	_, err := Update(client, &ProjectTemplate{GitRef: "main", Slug: "web-service", Name: "Web service"}, "")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.JSONEq(t, `{"Slug":"web-service","GitRef":"main","Name":"Web service","ManagedTemplateResources":null}`, requests[0].Body)
}

func TestUpdateInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := Update(client, nil, "")
	assert.Error(t, err)

	_, err = Update(client, &ProjectTemplate{Slug: "s", Name: "n"}, "")
	assert.ErrorContains(t, err, "GitRef")

	_, err = Update(client, &ProjectTemplate{GitRef: "main", Name: "n"}, "")
	assert.ErrorContains(t, err, "Slug")

	_, err = Update(client, &ProjectTemplate{GitRef: "main", Slug: "s"}, "")
	assert.ErrorContains(t, err, "Name")
}

func TestDelete(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{}`)

	require.NoError(t, Delete(client, "refs/heads/main", "web-service", DeleteOptions{}))
	require.NoError(t, Delete(client, "main", "web-service", DeleteOptions{ChangeDescription: "Remove", DeleteAllVersions: true}))

	require.Len(t, requests, 2)
	assert.Equal(t, http.MethodDelete, requests[0].Method)
	assert.Equal(t, "/api/experimental/platformhub/refs%2Fheads%2Fmain/projecttemplates/web-service", requests[0].URI)
	assert.Equal(t, "/api/experimental/platformhub/main/projecttemplates/web-service?changeDescription=Remove&deleteAllVersions=true", requests[1].URI)
}

func TestDeleteInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	assert.Error(t, Delete(client, "", "web-service", DeleteOptions{}))
	assert.Error(t, Delete(client, "main", "", DeleteOptions{}))
}

const projectTemplateVersionResponse = `{
  "Id": "ProjectTemplateVersions-3",
  "Name": "Web service",
  "Slug": "web-service",
  "Description": null,
  "GitRef": "refs/heads/main",
  "GitCommit": "0f6c2b1d9a8e7f6c5b4a39281706f5e4d3c2b1a0",
  "Version": "1.0.0",
  "PublishedDate": "2026-12-03T01:02:03+00:00",
  "ReleaseNotes": "First release",
  "IsPreRelease": false,
  "Icon": null,
  "TenantedDeploymentMode": "Untenanted",
  "Persistence": "Octopus",
  "ManagedTemplateResources": [],
  "Steps": [ { "Id": "s-1", "Name": "Approve", "Slug": "approve", "Type": "Step", "Actions": [] } ],
  "Slots": [ { "Id": "slot-1", "Name": "Deploy", "Slug": "deploy", "Type": "Slot", "Description": "Project steps" } ]
}`

func TestCreateVersion(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, projectTemplateVersionResponse)

	version, err := CreateVersion(client, VersionDraft{GitRef: "refs/heads/main", Slug: "web-service", Version: "1.0.0", ReleaseNotes: "First release"})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPost, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/projecttemplates/web-service/versions", requests[0].URI)
	assert.JSONEq(t, `{"Slug":"web-service","GitRef":"refs/heads/main","Version":"1.0.0","ReleaseNotes":"First release"}`, requests[0].Body)

	assert.Equal(t, "ProjectTemplateVersions-3", version.ID)
	assert.Equal(t, "First release", version.ReleaseNotes)
	assert.Equal(t, core.TenantedDeploymentMode("Untenanted"), version.TenantedDeploymentMode)
	require.Len(t, version.Steps, 1)
	assert.Equal(t, "approve", version.Steps[0].Slug)
	require.Len(t, version.Slots, 1)
	assert.Equal(t, "deploy", version.Slots[0].Slug)
	assert.Equal(t, "Project steps", version.Slots[0].Description)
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
	client := newTestClient(t, &requests, `{"ProjectTemplateVersions":[`+projectTemplateVersionResponse+`]}`)

	versions, err := ListVersions(client, VersionsQuery{Slug: "web-service", Skip: 10, Take: 5})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/projecttemplates/web-service/versions?skip=10&take=5", requests[0].URI)
	require.Len(t, versions, 1)
	assert.Equal(t, "1.0.0", versions[0].Version)
}

func TestListVersionsDefaultsPaging(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{"ProjectTemplateVersions":[]}`)

	_, err := ListVersions(client, VersionsQuery{Slug: "web-service"})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, "/api/platformhub/projecttemplates/web-service/versions?skip=0&take=30", requests[0].URI)
}

func TestGetSharingConfiguration(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{"IndividuallySharedSpaceIds":[],"SharedToAllSpaces":true}`)

	sharing, err := GetSharingConfiguration(client, "web-service")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/projecttemplates/web-service/share", requests[0].URI)
	assert.Empty(t, sharing.IndividuallySharedSpaceIDs)
	assert.True(t, sharing.SharedToAllSpaces)
}

func TestShareWithSpaces(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{"IndividuallySharedSpaceIds":["Spaces-1"],"IndividuallyUnsharedSpaceIds":[],"SharedToAllSpaces":false}`)

	result, err := ShareWithSpaces(client, Share{GitRef: "refs/heads/main", Slug: "web-service", IndividuallySharedSpaceIDs: []string{"Spaces-1"}})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPost, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/projecttemplates/web-service/share", requests[0].URI)
	assert.JSONEq(t, `{"Slug":"web-service","GitRef":"refs/heads/main","IndividuallySharedSpaceIds":["Spaces-1"],"ShareToAllSpaces":false}`, requests[0].Body)
	assert.Equal(t, []string{"Spaces-1"}, result.IndividuallySharedSpaceIDs)
	assert.Empty(t, result.IndividuallyUnsharedSpaceIDs)
}

func TestShareWithSpacesSendsEmptySpaceList(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{"IndividuallySharedSpaceIds":[],"IndividuallyUnsharedSpaceIds":["Spaces-1"],"SharedToAllSpaces":false}`)

	_, err := ShareWithSpaces(client, Share{GitRef: "main", Slug: "web-service"})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.JSONEq(t, `{"Slug":"web-service","GitRef":"main","IndividuallySharedSpaceIds":[],"ShareToAllSpaces":false}`, requests[0].Body)
}

func TestShareWithSpacesInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := ShareWithSpaces(client, Share{Slug: "web-service"})
	assert.ErrorContains(t, err, "GitRef")

	_, err = ShareWithSpaces(client, Share{GitRef: "main"})
	assert.ErrorContains(t, err, "Slug")
}

func TestGetLink(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{"Link":"https://github.com/acme/platform-hub/tree/main/.octopus/project-templates/web-service"}`)

	link, err := GetLink(client, "refs/heads/main", "web-service")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/projecttemplates/web-service/link", requests[0].URI)
	assert.Equal(t, "https://github.com/acme/platform-hub/tree/main/.octopus/project-templates/web-service", link)
}

func TestGetLinkInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := GetLink(client, "", "web-service")
	assert.ErrorContains(t, err, "gitRef")

	_, err = GetLink(client, "main", "")
	assert.ErrorContains(t, err, "slug")
}

func TestListPublishedRefs(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `[
	  { "Name": "main", "CanonicalName": "refs/heads/main" },
	  { "Name": "v1", "CanonicalName": "refs/tags/v1" }
	]`)

	refs, err := ListPublishedRefs(client, "web-service")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/bff/platformhub/projecttemplates/web-service/published-refs", requests[0].URI)
	assert.Equal(t, []*PublishedRef{
		{Name: "main", CanonicalName: "refs/heads/main"},
		{Name: "v1", CanonicalName: "refs/tags/v1"},
	}, refs)
}

func TestListPublishedRefsInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := ListPublishedRefs(client, "")
	assert.ErrorContains(t, err, "slug")
}
