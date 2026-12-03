package platformhubfeeds

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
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
	client := newTestClient(t, &requests, serverFeedResponses[feeds.FeedTypeDocker])

	feed, err := NewPlatformHubDockerFeed("docker", "https://index.docker.io")
	require.NoError(t, err)
	feed.Username = "u"
	feed.Password = core.NewSensitiveValue("secret")

	created, err := Add(client, feed)
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPost, requests[0].Method)
	assert.Equal(t, "/api/platformhub/feeds", requests[0].URI)

	var body map[string]any
	require.NoError(t, json.Unmarshal([]byte(requests[0].Body), &body))
	assert.Equal(t, "Docker", body["FeedType"])
	assert.Equal(t, "docker", body["Name"])
	assert.Equal(t, "https://index.docker.io", body["FeedUri"])
	assert.Equal(t, map[string]any{"HasValue": true, "NewValue": "secret", "Hint": nil}, body["Password"])

	dockerFeed, ok := created.(*PlatformHubDockerFeed)
	require.True(t, ok)
	assert.Equal(t, "Feeds-4", dockerFeed.GetID())
	assert.Equal(t, 4, dockerFeed.DownloadAttempts)
}

func TestAddInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	created, err := Add(client, nil)
	require.Error(t, err)
	require.Nil(t, created)

	created, err = Add(client, NewPlatformHubFeedResource("", feeds.FeedTypeDocker))
	require.Error(t, err)
	require.Nil(t, created)
}

func TestGetByID(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, serverFeedResponses[feeds.FeedTypeS3])

	feed, err := GetByID(client, "Feeds-14")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/feeds/Feeds-14", requests[0].URI)

	s3Feed, ok := feed.(*PlatformHubS3Feed)
	require.True(t, ok)
	assert.Equal(t, "Feeds-14", s3Feed.GetID())

	_, err = GetByID(client, "")
	require.Error(t, err)
}

func TestUpdate(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, serverFeedResponses[feeds.FeedTypeHelm])

	feed, err := NewPlatformHubHelmFeed("helm", "https://charts.example.com")
	require.NoError(t, err)
	feed.ID = "Feeds-8"
	feed.Password = &core.SensitiveValue{HasValue: true}

	updated, err := Update(client, feed)
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPut, requests[0].Method)
	assert.Equal(t, "/api/platformhub/feeds/Feeds-8", requests[0].URI)

	var body map[string]any
	require.NoError(t, json.Unmarshal([]byte(requests[0].Body), &body))
	assert.Equal(t, "Feeds-8", body["Id"])
	assert.Equal(t, map[string]any{"HasValue": true, "NewValue": nil, "Hint": nil}, body["Password"])

	helmFeed, ok := updated.(*PlatformHubHelmFeed)
	require.True(t, ok)
	assert.Equal(t, "u", helmFeed.Username)
}

func TestUpdateInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	updated, err := Update(client, nil)
	require.Error(t, err)
	require.Nil(t, updated)

	feed, err := NewPlatformHubHelmFeed("helm", "https://charts.example.com")
	require.NoError(t, err)
	updated, err = Update(client, feed)
	require.Error(t, err)
	require.Nil(t, updated)

	feed.ID = "Feeds-1"
	feed.Name = ""
	updated, err = Update(client, feed)
	require.Error(t, err)
	require.Nil(t, updated)
}

func TestDelete(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{}`)

	require.NoError(t, Delete(client, "Feeds-1"))

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodDelete, requests[0].Method)
	assert.Equal(t, "/api/platformhub/feeds/Feeds-1", requests[0].URI)

	require.Error(t, Delete(client, ""))
}

func TestList(t *testing.T) {
	payload := `{
		"ItemType": "PlatformHubFeed",
		"TotalResults": 12,
		"ItemsPerPage": 2,
		"NumberOfPages": 6,
		"LastPageNumber": 5,
		"Items": [` + serverFeedResponses[feeds.FeedTypeDocker] + `,` + serverFeedResponses[feeds.FeedTypeS3] + `]
	}`

	var requests []recordedRequest
	client := newTestClient(t, &requests, payload)

	result, err := List(client, PlatformHubFeedsQuery{
		FeedTypes:   []feeds.FeedType{feeds.FeedTypeDocker, feeds.FeedTypeS3},
		IDs:         []string{"Feeds-4", "Feeds-14"},
		Name:        "exact",
		PartialName: "part",
		Skip:        2,
		Take:        2,
	})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, "/api/platformhub/feeds?skip=2&take=2&partialName=part&name=exact&ids=Feeds-4&ids=Feeds-14&feedType=Docker&feedType=S3", requests[0].URI)

	assert.Equal(t, 12, result.TotalResults)
	assert.Equal(t, 2, result.ItemsPerPage)
	assert.Equal(t, "PlatformHubFeed", result.ItemType)
	require.Len(t, result.Items, 2)
	assert.IsType(t, &PlatformHubDockerFeed{}, result.Items[0])
	assert.IsType(t, &PlatformHubS3Feed{}, result.Items[1])
}

func TestListWithoutQuery(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{"ItemType":"PlatformHubFeed","TotalResults":0,"ItemsPerPage":30,"Items":[]}`)

	result, err := List(client, PlatformHubFeedsQuery{})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, "/api/platformhub/feeds", requests[0].URI)
	assert.Empty(t, result.Items)
}
