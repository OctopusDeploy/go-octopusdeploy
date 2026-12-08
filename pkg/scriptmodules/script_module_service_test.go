package scriptmodules

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/variables"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/uritemplates"
)

type testClient struct {
	httpSession *newclient.HttpSession
}

func (c *testClient) HttpSession() *newclient.HttpSession { return c.httpSession }
func (c *testClient) URITemplateCache() *uritemplates.URITemplateCache {
	return uritemplates.NewUriTemplateCache()
}
func (c *testClient) GetSpaceID() string { return "Spaces-1" }

// Octopus rejects a duplicate name on create. Add used to ignore that error and
// panic reading the nil response.
func TestScriptModuleAddReturnsAPIErrorWhenCreateIsRejected(t *testing.T) {
	const duplicateNameError = "A library variable set or script module with this name already exists. Please choose a different name."

	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"ErrorMessage":"There was a problem with your request.","Errors":["` + duplicateNameError + `"]}`))
	}))
	defer server.Close()

	baseURL, err := url.Parse(server.URL + "/")
	require.NoError(t, err)
	client := &testClient{httpSession: &newclient.HttpSession{HttpClient: server.Client(), BaseURL: baseURL}}

	scriptModule := variables.NewScriptModule("Duplicate")
	scriptModule.SpaceID = "Spaces-1"

	created, err := Add(client, scriptModule)

	require.Nil(t, created)
	var apiError *core.APIError
	require.ErrorAs(t, err, &apiError)
	require.Equal(t, http.StatusBadRequest, apiError.StatusCode)
	require.Equal(t, []string{duplicateNameError}, apiError.Errors)
	require.Equal(t, []string{"POST /api/Spaces-1/libraryvariablesets"}, requests)
}
