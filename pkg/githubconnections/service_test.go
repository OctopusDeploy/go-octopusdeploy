package githubconnections

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
)

type recordedRequest struct {
	Method string
	URI    string
	Body   string
}

// newTestClient returns a client in the given space pointed at a server that
// records each request and replies with the given status and payload.
func newTestClient(t *testing.T, spaceID string, requests *[]recordedRequest, status int, payload string) newclient.Client {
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

	return newclient.NewClientS(&newclient.HttpSession{HttpClient: server.Client(), BaseURL: baseURL}, spaceID)
}

func TestList(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, "Spaces-1", &requests, http.StatusOK, `{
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
	        "AllRepositories": true
	      }
	    }
	  ],
	  "ItemsPerPage": 10,
	  "NumberOfPages": 1,
	  "TotalResults": 1
	}`)

	result, err := List(client, "", 0, 10)
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/Spaces-1/github/connections?skip=0&take=10", requests[0].URI)
	assert.Equal(t, 1, result.TotalResults)
	require.Len(t, result.Connections, 1)
	assert.Equal(t, ConnectionStatusConnected, result.Connections[0].Status)
	assert.True(t, result.Connections[0].Installation.AllRepositories)
}

func TestListInAnotherSpace(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, "Spaces-1", &requests, http.StatusOK, `{"Connections":[],"ItemsPerPage":30,"NumberOfPages":0,"TotalResults":0}`)

	_, err := List(client, "Spaces-2", 30, 30)
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, "/api/Spaces-2/github/connections?skip=30&take=30", requests[0].URI)
}

func TestListWithoutSpace(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := List(client, "", 0, 10)
	assert.Error(t, err)
}

func TestGetByID(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, "Spaces-1", &requests, http.StatusOK, `{
	  "SpaceId": "Spaces-1",
	  "Id": "GitHubAppConnections-1",
	  "Installation": {
	    "InstallationId": "12345",
	    "AccountId": "678",
	    "AccountLogin": "OctopusDeploy",
	    "AccountAvatarUrl": "https://avatars.githubusercontent.com/u/678",
	    "AccountType": "Organization",
	    "AllRepositories": false
	  },
	  "Repositories": [
	    {
	      "RepositoryId": "111",
	      "RepositoryName": "OctopusDeploy/hello",
	      "IsAdmin": true,
	      "IsPrivate": false,
	      "Visibility": "public",
	      "GitUrl": "https://github.com/OctopusDeploy/hello.git",
	      "DefaultBranch": "main"
	    }
	  ],
	  "UnknownRepositories": [ { "RepositoryId": "222" } ],
	  "Status": "Connected",
	  "StatusUserMessage": null
	}`)

	connection, err := GetByID(client, "", "GitHubAppConnections-1")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/Spaces-1/github/connections/GitHubAppConnections-1", requests[0].URI)
	assert.Equal(t, "GitHubAppConnections-1", connection.ID)
	assert.Equal(t, "Spaces-1", connection.SpaceID)
	assert.Equal(t, ConnectionStatusConnected, connection.Status)
	require.NotNil(t, connection.Installation)
	assert.Equal(t, "12345", connection.Installation.InstallationID)
	require.Len(t, connection.Repositories, 1)
	assert.Equal(t, "OctopusDeploy/hello", connection.Repositories[0].RepositoryName)
	require.Len(t, connection.UnknownRepositories, 1)
	assert.Equal(t, "222", connection.UnknownRepositories[0].RepositoryID)
}

func TestGetByIDInvalid(t *testing.T) {
	client := newclient.NewClientS(&newclient.HttpSession{}, "Spaces-1")

	_, err := GetByID(client, "", "")
	assert.Error(t, err)
}

func TestAdd(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, "Spaces-1", &requests, http.StatusCreated, `"GitHubAppConnections-4"`)

	id, err := Add(client, "Spaces-2", "12345", []string{"111"})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPost, requests[0].Method)
	assert.Equal(t, "/api/Spaces-2/github/connections", requests[0].URI)
	assert.JSONEq(t, `{"InstallationId":"12345","RepositoryIds":["111"]}`, requests[0].Body)
	assert.Equal(t, "GitHubAppConnections-4", id)
}

func TestAddSendsEmptyRepositoryList(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, "Spaces-1", &requests, http.StatusCreated, `"GitHubAppConnections-4"`)

	_, err := Add(client, "", "12345", nil)
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, "/api/Spaces-1/github/connections", requests[0].URI)
	assert.JSONEq(t, `{"InstallationId":"12345","RepositoryIds":[]}`, requests[0].Body)
}

func TestAddReturnsServerErrors(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, "Spaces-1", &requests, http.StatusBadRequest, `{
	  "ErrorMessage": "There was a problem with your request.",
	  "Errors": ["There is no valid GitHub token for the current user. Authorize to continue."]
	}`)

	id, err := Add(client, "", "12345", []string{"111"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "There is no valid GitHub token for the current user")
	assert.Empty(t, id)
}

func TestAddInvalid(t *testing.T) {
	_, err := Add(newclient.NewClientS(&newclient.HttpSession{}, "Spaces-1"), "", "", []string{"111"})
	assert.Error(t, err)

	_, err = Add(newclient.NewClient(&newclient.HttpSession{}), "", "12345", []string{"111"})
	assert.Error(t, err)
}

func TestUpdate(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, "Spaces-1", &requests, http.StatusOK, `{}`)

	require.NoError(t, Update(client, "", "GitHubAppConnections-4", []string{"111", "333"}))

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPut, requests[0].Method)
	assert.Equal(t, "/api/Spaces-1/github/connections/GitHubAppConnections-4", requests[0].URI)
	assert.JSONEq(t, `{"RepositoryIds":["111","333"]}`, requests[0].Body)
}

func TestUpdateInvalid(t *testing.T) {
	client := newclient.NewClientS(&newclient.HttpSession{}, "Spaces-1")

	assert.Error(t, Update(client, "", "", []string{"111"}))
}

func TestDelete(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, "Spaces-1", &requests, http.StatusOK, `{}`)

	require.NoError(t, Delete(client, "Spaces-3", "GitHubAppConnections-4"))

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodDelete, requests[0].Method)
	assert.Equal(t, "/api/Spaces-3/github/connections/GitHubAppConnections-4", requests[0].URI)
	assert.Empty(t, requests[0].Body)
}

func TestDeleteInvalid(t *testing.T) {
	client := newclient.NewClientS(&newclient.HttpSession{}, "Spaces-1")

	assert.Error(t, Delete(client, "", ""))
}
