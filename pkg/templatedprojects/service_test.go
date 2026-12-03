package templatedprojects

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
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprocesstemplates"
)

type recordedRequest struct {
	Method string
	URI    string
	Body   string
}

// newTestClient returns a client in Spaces-1 pointed at a server that records
// each request and replies with the given payload.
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

	return newclient.NewClientS(&newclient.HttpSession{HttpClient: server.Client(), BaseURL: baseURL}, "Spaces-1")
}

// parametersResponse is shaped like the server's ProjectTemplateParametersResource.
const parametersResponse = `{
  "Parameters": [
    {
      "Name": "Environments",
      "Label": "Environments",
      "HelpText": "",
      "DisplaySettings": { "Octopus.ControlType": "Environments" },
      "Values": []
    }
  ],
  "ParameterValues": [
    { "Type": "String", "Value": "Environments-1,Environments-2", "Name": "Environments" },
    { "Type": "Sensitive", "Value": { "HasValue": true, "NewValue": null, "Hint": null }, "Name": "Password" },
    { "Type": "Package", "PackageId": "app", "Feed": "Feeds-1", "Version": null, "Name": "App" }
  ]
}`

const parameterValuesResponse = `[
  { "Type": "String", "Value": "Environments-1", "Name": "Environments" }
]`

func TestGetSummary(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{
	  "Id": "refs/heads/main|web-service",
	  "Name": "Web service",
	  "GitRef": "refs/heads/main",
	  "Slug": "web-service",
	  "Description": null,
	  "Icon": { "Id": "globe", "Color": "#3CA4F3" },
	  "Version": "1.2.0"
	}`)

	summary, err := GetSummary(client, "", "Projects-1")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/Spaces-1/projects/Projects-1/template/summary", requests[0].URI)
	assert.Equal(t, &TemplateSummary{
		ID:      "refs/heads/main|web-service",
		Name:    "Web service",
		GitRef:  "refs/heads/main",
		Slug:    "web-service",
		Icon:    &platformhubprocesstemplates.Icon{ID: "globe", Color: "#3CA4F3"},
		Version: "1.2.0",
	}, summary)
}

func TestGetSummaryInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := GetSummary(client, "Spaces-1", "")
	assert.ErrorContains(t, err, "projectID")

	_, err = GetSummary(client, "", "Projects-1")
	assert.Error(t, err)
}

func TestGetParameters(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, parametersResponse)

	parameters, err := GetParameters(client, "Spaces-2", "Projects-1")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/Spaces-2/projects/Projects-1/template/parameters", requests[0].URI)

	require.Len(t, parameters.Parameters, 1)
	assert.Equal(t, "Environments", parameters.Parameters[0].Name)
	require.Len(t, parameters.ParameterValues, 3)

	environments := parameters.ParameterValues[0]
	assert.Equal(t, ParameterValueTypeString, environments.Type)
	require.NotNil(t, environments.Value)
	assert.False(t, environments.Value.IsSensitive)
	assert.Equal(t, "Environments-1,Environments-2", environments.Value.Value)

	password := parameters.ParameterValues[1]
	assert.Equal(t, ParameterValueTypeSensitive, password.Type)
	require.NotNil(t, password.Value)
	assert.True(t, password.Value.IsSensitive)
	assert.True(t, password.Value.SensitiveValue.HasValue)
	assert.Nil(t, password.Value.SensitiveValue.NewValue)

	app := parameters.ParameterValues[2]
	assert.Equal(t, &ParameterValue{Name: "App", Type: ParameterValueTypePackage, PackageID: "app", Feed: "Feeds-1"}, app)
}

func TestGetParametersByGitRef(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, parametersResponse)

	_, err := GetParametersByGitRef(client, "", "Projects-1", "refs/heads/main")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, "/api/Spaces-1/projects/Projects-1/refs%2Fheads%2Fmain/template/parameters", requests[0].URI)
}

func TestGetParametersByGitRefInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := GetParametersByGitRef(client, "Spaces-1", "Projects-1", "")
	assert.ErrorContains(t, err, "gitRef")
}

func TestUpdateParameterValues(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, parameterValuesResponse)

	values, err := UpdateParameterValues(client, "", "Projects-1", []*ParameterValue{
		NewParameterValue("Environments", "Environments-1"),
		NewSensitiveParameterValue("Password", "secret"),
		NewPackageParameterValue("App", "app", "Feeds-1", ""),
		nil,
	})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPut, requests[0].Method)
	assert.Equal(t, "/api/Spaces-1/projects/Projects-1/template/parameters", requests[0].URI)
	assert.JSONEq(t, `{
	  "ParameterValues": [
	    { "Name": "Environments", "Type": "String", "Value": "Environments-1" },
	    { "Name": "Password", "Type": "Sensitive", "Value": { "HasValue": true, "NewValue": "secret", "Hint": null } },
	    { "Name": "App", "Type": "Package", "PackageId": "app", "Feed": "Feeds-1" }
	  ]
	}`, requests[0].Body)

	require.Len(t, values, 1)
	assert.Equal(t, "Environments", values[0].Name)
	assert.Equal(t, "Environments-1", values[0].Value.Value)
}

func TestUpdateParameterValuesSendsEmptyList(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `[]`)

	values, err := UpdateParameterValues(client, "", "Projects-1", nil)
	require.NoError(t, err)
	assert.Empty(t, values)

	require.Len(t, requests, 1)
	assert.JSONEq(t, `{"ParameterValues":[]}`, requests[0].Body)
}

func TestUpdateParameterValuesByGitRef(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, parameterValuesResponse)

	_, err := UpdateParameterValuesByGitRef(client, "", "Projects-1", "main", []*ParameterValue{NewParameterValue("Environments", "Environments-1")}, "Set values")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPut, requests[0].Method)
	assert.Equal(t, "/api/Spaces-1/projects/Projects-1/main/template/parameters", requests[0].URI)
	assert.JSONEq(t, `{
	  "ParameterValues": [{ "Name": "Environments", "Type": "String", "Value": "Environments-1" }],
	  "ChangeDescription": "Set values"
	}`, requests[0].Body)
}

func TestUpdateParameterValuesInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := UpdateParameterValues(client, "Spaces-1", "", nil)
	assert.ErrorContains(t, err, "projectID")

	_, err = UpdateParameterValuesByGitRef(client, "Spaces-1", "Projects-1", "", nil, "")
	assert.ErrorContains(t, err, "gitRef")
}

func TestGetValuesStatus(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{"HasValidTemplateValues":true}`)

	status, err := GetValuesStatus(client, "", "Projects-1")
	require.NoError(t, err)
	assert.True(t, status.HasValidTemplateValues)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/bff/spaces/Spaces-1/projects/Projects-1/template/valuesstatus", requests[0].URI)
}

func TestGetValuesStatusByGitRef(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{"HasValidTemplateValues":false}`)

	status, err := GetValuesStatusByGitRef(client, "", "Projects-1", "refs/heads/main")
	require.NoError(t, err)
	assert.False(t, status.HasValidTemplateValues)

	require.Len(t, requests, 1)
	assert.Equal(t, "/bff/spaces/Spaces-1/projects/Projects-1/refs%2Fheads%2Fmain/template/valuesstatus", requests[0].URI)
}

func TestGetValuesStatusInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := GetValuesStatus(client, "Spaces-1", "")
	assert.ErrorContains(t, err, "projectID")

	_, err = GetValuesStatusByGitRef(client, "Spaces-1", "Projects-1", "")
	assert.ErrorContains(t, err, "gitRef")
}

func TestListAvailableProjectTemplates(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{
	  "ProjectTemplates": [
	    {
	      "Slug": "web-service",
	      "Name": "Web service",
	      "Description": null,
	      "Icon": null,
	      "LatestVersion": { "Version": "1.0.0", "PublishedDate": "2026-12-03T05:46:07.925+00:00", "Persistence": "Octopus" },
	      "LatestPreReleaseVersion": null
	    }
	  ],
	  "TotalResults": 1,
	  "ItemsPerPage": 200
	}`)

	result, err := ListAvailableProjectTemplates(client, AvailableProjectTemplatesQuery{PartialName: "web", Skip: 1, Take: 5})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/Spaces-1/projecttemplates?partialName=web&skip=1&take=5", requests[0].URI)
	assert.Equal(t, 1, result.TotalResults)
	require.Len(t, result.ProjectTemplates, 1)

	available := result.ProjectTemplates[0]
	assert.Equal(t, "web-service", available.Slug)
	assert.Nil(t, available.LatestPreReleaseVersion)
	require.NotNil(t, available.LatestVersion)
	assert.Equal(t, "1.0.0", available.LatestVersion.Version)
	assert.Equal(t, "Octopus", available.LatestVersion.Persistence)
	require.NotNil(t, available.LatestVersion.PublishedDate)
	assert.Equal(t, time.Date(2026, 12, 3, 5, 46, 7, 925000000, time.UTC), available.LatestVersion.PublishedDate.UTC())
}

func TestListAvailableProjectTemplatesInOtherSpace(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{"ProjectTemplates":[],"TotalResults":0,"ItemsPerPage":200}`)

	_, err := ListAvailableProjectTemplates(client, AvailableProjectTemplatesQuery{SpaceID: "Spaces-2"})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, "/api/Spaces-2/projecttemplates", requests[0].URI)
}

func TestGetVersionSummary(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{
	  "ProjectTemplateSlug": "web-service",
	  "LatestPreReleaseVersion": "1.1.0-beta.1",
	  "LatestStableVersion": "1.0.0",
	  "IsOnlyPreRelease": false
	}`)

	summary, err := GetVersionSummary(client, "", "web-service")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/Spaces-1/projecttemplates/web-service/versionsummary", requests[0].URI)
	assert.Equal(t, &VersionSummary{
		ProjectTemplateSlug:     "web-service",
		LatestPreReleaseVersion: "1.1.0-beta.1",
		LatestStableVersion:     "1.0.0",
	}, summary)
}

func TestGetVersionSummaryInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := GetVersionSummary(client, "Spaces-1", "")
	assert.ErrorContains(t, err, "slug")
}
