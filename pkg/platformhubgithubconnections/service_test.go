package platformhubgithubconnections

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/githubconnections"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
)

// newTestClient returns a client pointed at a server that records the requested URI and
// replies with the given payloads, one per request in order.
func newTestClient(t *testing.T, requested *[]string, payloads ...string) newclient.Client {
	t.Helper()

	call := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*requested = append(*requested, r.URL.RequestURI())
		payload := payloads[len(payloads)-1]
		if call < len(payloads) {
			payload = payloads[call]
		}
		call++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(payload))
	}))
	t.Cleanup(server.Close)

	baseURL, err := url.Parse(server.URL + "/")
	require.NoError(t, err)

	return newclient.NewClient(&newclient.HttpSession{HttpClient: server.Client(), BaseURL: baseURL})
}

func TestList(t *testing.T) {
	const payload = `{
	  "Connections": [
	    {
	      "Id": "GitHubAppConnections-1",
	      "Status": "Connected",
	      "Installation": {
	        "InstallationId": "12345",
	        "AccountId": "678",
	        "AccountLogin": "OctopusDeploy",
	        "AccountAvatarUrl": "https://avatars.githubusercontent.com/u/678",
	        "AccountType": "Organization",
	        "AllRepositories": false
	      }
	    },
	    { "Id": "GitHubAppConnections-2", "Status": "InstallationSuspended" }
	  ],
	  "ItemsPerPage": 30,
	  "NumberOfPages": 1,
	  "TotalResults": 2
	}`

	var requested []string
	client := newTestClient(t, &requested, payload)

	result, err := List(client, 0, 30)
	require.NoError(t, err)

	// skip and take are [Required] on the server contract, so a zero skip must still be sent.
	require.Len(t, requested, 1)
	assert.Equal(t, "/api/platformhub/github/connections?skip=0&take=30", requested[0])

	require.Len(t, result.Connections, 2)
	assert.Equal(t, 2, result.TotalResults)
	assert.Equal(t, "GitHubAppConnections-1", result.Connections[0].ID)
	assert.Equal(t, githubconnections.ConnectionStatusConnected, result.Connections[0].Status)
	require.NotNil(t, result.Connections[0].Installation)
	assert.Equal(t, "OctopusDeploy", result.Connections[0].Installation.AccountLogin)
	assert.Equal(t, "Organization", result.Connections[0].Installation.AccountType)
	assert.False(t, result.Connections[0].Installation.AllRepositories)
	assert.Equal(t, githubconnections.ConnectionStatusInstallationSuspended, result.Connections[1].Status)
	assert.Nil(t, result.Connections[1].Installation)
}

func TestGetByID(t *testing.T) {
	const payload = `{
	  "Id": "GitHubAppConnections-1",
	  "Status": "Connected",
	  "StatusUserMessage": "All good",
	  "Installation": { "InstallationId": "12345", "AccountLogin": "OctopusDeploy", "AccountType": "Organization" },
	  "Repositories": [
	    {
	      "RepositoryId": "R_1",
	      "RepositoryName": "hub",
	      "IsAdmin": true,
	      "IsPrivate": true,
	      "Visibility": "private",
	      "Language": "Go",
	      "GitUrl": "https://github.com/OctopusDeploy/hub.git",
	      "DefaultBranch": "main"
	    }
	  ],
	  "UnknownRepositories": [{ "RepositoryId": "R_2" }]
	}`

	var requested []string
	client := newTestClient(t, &requested, payload)

	connection, err := GetByID(client, "GitHubAppConnections-1")
	require.NoError(t, err)

	assert.Equal(t, "/api/platformhub/github/connections/GitHubAppConnections-1", requested[0])
	assert.Equal(t, githubconnections.ConnectionStatusConnected, connection.Status)
	assert.Equal(t, "All good", connection.StatusUserMessage)
	require.Len(t, connection.Repositories, 1)
	assert.Equal(t, "https://github.com/OctopusDeploy/hub.git", connection.Repositories[0].GitURL)
	assert.Equal(t, "main", connection.Repositories[0].DefaultBranch)
	require.Len(t, connection.UnknownRepositories, 1)
	assert.Equal(t, "R_2", connection.UnknownRepositories[0].RepositoryID)
}

func TestGetByIDWithEmptyID(t *testing.T) {
	var requested []string
	client := newTestClient(t, &requested, `{}`)

	connection, err := GetByID(client, "")
	require.Error(t, err)
	require.Nil(t, connection)
	assert.Empty(t, requested)
}

func TestGetRepositories(t *testing.T) {
	const payload = `{
	  "Repositories": [
	    { "RepositoryId": "R_1", "RepositoryName": "hub", "GitUrl": "https://github.com/OctopusDeploy/hub.git", "DefaultBranch": "main" },
	    { "RepositoryId": "R_2", "RepositoryName": "other", "GitUrl": "https://github.com/OctopusDeploy/other.git", "DefaultBranch": "trunk" }
	  ]
	}`

	var requested []string
	client := newTestClient(t, &requested, payload)

	repositories, err := GetRepositories(client, "GitHubAppConnections-1")
	require.NoError(t, err)

	assert.Equal(t, "/api/platformhub/github/connections/GitHubAppConnections-1/repositories", requested[0])
	require.Len(t, repositories, 2)
	assert.Equal(t, "trunk", repositories[1].DefaultBranch)
}

func TestGetRepositoriesWithEmptyConnectionID(t *testing.T) {
	var requested []string
	client := newTestClient(t, &requested, `{}`)

	repositories, err := GetRepositories(client, "")
	require.Error(t, err)
	require.Nil(t, repositories)
	assert.Empty(t, requested)
}

type recordedRequest struct {
	Method string
	URI    string
	Body   string
}

// newRecordingClient returns a client pointed at a server that records each
// request and replies with the given status and payload.
func newRecordingClient(t *testing.T, requests *[]recordedRequest, status int, payload string) newclient.Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*requests = append(*requests, recordedRequest{Method: r.Method, URI: r.URL.RequestURI(), Body: string(body)})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(payload))
	}))
	t.Cleanup(server.Close)

	baseURL, err := url.Parse(server.URL + "/")
	require.NoError(t, err)

	return newclient.NewClient(&newclient.HttpSession{HttpClient: server.Client(), BaseURL: baseURL})
}

func TestAdd(t *testing.T) {
	var requests []recordedRequest
	client := newRecordingClient(t, &requests, http.StatusCreated, `"GitHubAppConnections-3"`)

	id, err := Add(client, "12345", []string{"111", "222"})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPost, requests[0].Method)
	assert.Equal(t, "/api/platformhub/github/connections", requests[0].URI)
	assert.JSONEq(t, `{"InstallationId":"12345","RepositoryIds":["111","222"]}`, requests[0].Body)
	assert.Equal(t, "GitHubAppConnections-3", id)
}

func TestAddSendsEmptyRepositoryList(t *testing.T) {
	var requests []recordedRequest
	client := newRecordingClient(t, &requests, http.StatusCreated, `"GitHubAppConnections-3"`)

	_, err := Add(client, "12345", nil)
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.JSONEq(t, `{"InstallationId":"12345","RepositoryIds":[]}`, requests[0].Body)
}

func TestAddReturnsServerErrors(t *testing.T) {
	var requests []recordedRequest
	client := newRecordingClient(t, &requests, http.StatusBadRequest, `{
	  "ErrorMessage": "There was a problem with your request.",
	  "Errors": ["There is no valid GitHub token for the current user. Authorize to continue."]
	}`)

	id, err := Add(client, "12345", []string{"111"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "There is no valid GitHub token for the current user")
	assert.Empty(t, id)
}

func TestAddInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := Add(client, "", []string{"111"})
	assert.Error(t, err)
}

func TestUpdate(t *testing.T) {
	var requests []recordedRequest
	client := newRecordingClient(t, &requests, http.StatusOK, `{}`)

	require.NoError(t, Update(client, "GitHubAppConnections-3", []string{"333"}))

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPut, requests[0].Method)
	assert.Equal(t, "/api/platformhub/github/connections/GitHubAppConnections-3", requests[0].URI)
	assert.JSONEq(t, `{"RepositoryIds":["333"]}`, requests[0].Body)
}

func TestUpdateInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	assert.Error(t, Update(client, "", []string{"333"}))
}

func TestDelete(t *testing.T) {
	var requests []recordedRequest
	client := newRecordingClient(t, &requests, http.StatusOK, `{}`)

	require.NoError(t, Delete(client, "GitHubAppConnections-3"))

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodDelete, requests[0].Method)
	assert.Equal(t, "/api/platformhub/github/connections/GitHubAppConnections-3", requests[0].URI)
	assert.Empty(t, requests[0].Body)
}

func TestDeleteInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	assert.Error(t, Delete(client, ""))
}
