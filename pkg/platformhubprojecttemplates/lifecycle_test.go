package platformhubprojecttemplates

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
)

// lifecycleResponse is shaped like the server's ProjectTemplateLifecycleResource.
const lifecycleResponse = `{
  "ProjectTemplateSlug": "web-service",
  "GitRef": "refs/heads/main",
  "Name": "Fast track",
  "Slug": "fast-track",
  "ReleaseRetentionPolicy": { "Strategy": "Default", "Unit": "Items", "QuantityToKeep": 0, "ShouldKeepForever": true },
  "TentacleRetentionPolicy": { "Strategy": "Count", "Unit": "Days", "QuantityToKeep": 5, "ShouldKeepForever": false },
  "Phases": [
    {
      "Name": "Test",
      "AutomaticEnvironments": ["TestEnvironments"],
      "ManualEnvironments": [],
      "MinimumEnvironmentsBeforePromotion": 1,
      "IsOptionalPhase": true,
      "IsPriorityPhase": false,
      "ReleaseRetentionPolicy": null,
      "TentacleRetentionPolicy": null
    }
  ],
  "Description": "Straight to test"
}`

const lifecyclesResponse = `{
  "ItemType": "ProjectTemplateLifecycle",
  "TotalResults": 1,
  "ItemsPerPage": 30,
  "NumberOfPages": 1,
  "LastPageNumber": 0,
  "Items": [` + lifecycleResponse + `]
}`

func TestListLifecycles(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, lifecyclesResponse)

	result, err := ListLifecycles(client, LifecyclesQuery{GitRef: "main", TemplateSlug: "web-service", PartialName: "fast", Skip: 30, Take: 30})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/main/projecttemplates/web-service/lifecycles?partialName=fast&skip=30&take=30", requests[0].URI)
	assert.Equal(t, 1, result.TotalResults)
	require.Len(t, result.Items, 1)

	lifecycle := result.Items[0]
	assert.Equal(t, "fast-track", lifecycle.Slug)
	assert.Equal(t, "Straight to test", lifecycle.Description)
	assert.Equal(t, &core.RetentionPeriod{Strategy: "Default", Unit: "Items", ShouldKeepForever: true}, lifecycle.ReleaseRetentionPolicy)
	assert.Equal(t, &core.RetentionPeriod{Strategy: "Count", Unit: "Days", QuantityToKeep: 5}, lifecycle.TentacleRetentionPolicy)
	require.Len(t, lifecycle.Phases, 1)
	assert.Equal(t, &Phase{
		Name:                               "Test",
		AutomaticEnvironments:              []string{"TestEnvironments"},
		ManualEnvironments:                 []string{},
		MinimumEnvironmentsBeforePromotion: 1,
		IsOptionalPhase:                    true,
	}, lifecycle.Phases[0])
}

func TestListLifecyclePreviews(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, lifecyclesResponse)

	result, err := ListLifecyclePreviews(client, LifecyclesQuery{GitRef: "main", TemplateSlug: "web-service"})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, "/api/platformhub/main/projecttemplates/web-service/lifecycles/previews", requests[0].URI)
	assert.Len(t, result.Items, 1)
}

func TestListLifecyclesInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := ListLifecycles(client, LifecyclesQuery{TemplateSlug: "web-service"})
	assert.ErrorContains(t, err, "GitRef")

	_, err = ListLifecyclePreviews(client, LifecyclesQuery{GitRef: "main"})
	assert.ErrorContains(t, err, "TemplateSlug")
}

func TestGetLifecycle(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, lifecycleResponse)

	lifecycle, err := GetLifecycle(client, "refs/heads/main", "web-service", "fast-track")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/projecttemplates/web-service/lifecycles/fast-track", requests[0].URI)
	assert.Equal(t, "Fast track", lifecycle.Name)
}

func TestGetLifecycleInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := GetLifecycle(client, "main", "web-service", "")
	assert.ErrorContains(t, err, "lifecycleSlug")
}

func TestAddLifecycle(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, lifecycleResponse)

	created, err := AddLifecycle(client, &Lifecycle{
		ProjectTemplateSlug: "web-service",
		GitRef:              "main",
		Name:                "Fast track",
		Slug:                "fast-track",
		Description:         "Straight to test",
		Phases: []*Phase{
			{Name: "Test", AutomaticEnvironments: []string{"TestEnvironments"}, MinimumEnvironmentsBeforePromotion: 1, IsOptionalPhase: true},
			nil,
		},
	}, "Add lifecycle")
	require.NoError(t, err)
	assert.Equal(t, "fast-track", created.Slug)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPost, requests[0].Method)
	assert.Equal(t, "/api/platformhub/main/projecttemplates/web-service/lifecycles", requests[0].URI)
	assert.JSONEq(t, `{
	  "GitRef": "main",
	  "TemplateSlug": "web-service",
	  "Name": "Fast track",
	  "Slug": "fast-track",
	  "Description": "Straight to test",
	  "Phases": [
	    {
	      "Name": "Test",
	      "AutomaticEnvironments": ["TestEnvironments"],
	      "ManualEnvironments": [],
	      "MinimumEnvironmentsBeforePromotion": 1,
	      "IsOptionalPhase": true,
	      "IsPriorityPhase": false
	    }
	  ],
	  "ChangeDescription": "Add lifecycle"
	}`, requests[0].Body)
}

func TestAddLifecycleWithoutPhases(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, lifecycleResponse)

	_, err := AddLifecycle(client, &Lifecycle{ProjectTemplateSlug: "web-service", GitRef: "main", Name: "Fast track"}, "")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.JSONEq(t, `{"GitRef":"main","TemplateSlug":"web-service","Name":"Fast track","Phases":[]}`, requests[0].Body)
}

func TestAddLifecycleInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := AddLifecycle(client, nil, "")
	assert.ErrorContains(t, err, "lifecycle")

	_, err = AddLifecycle(client, &Lifecycle{ProjectTemplateSlug: "web-service", Name: "Fast track"}, "")
	assert.ErrorContains(t, err, "GitRef")

	_, err = AddLifecycle(client, &Lifecycle{GitRef: "main", Name: "Fast track"}, "")
	assert.ErrorContains(t, err, "ProjectTemplateSlug")

	_, err = AddLifecycle(client, &Lifecycle{GitRef: "main", ProjectTemplateSlug: "web-service"}, "")
	assert.ErrorContains(t, err, "Name")
}

func TestUpdateLifecycle(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, lifecycleResponse)

	_, err := UpdateLifecycle(client, &Lifecycle{
		ProjectTemplateSlug:    "web-service",
		GitRef:                 "main",
		Name:                   "Fast track",
		Slug:                   "fast-track",
		ReleaseRetentionPolicy: &core.RetentionPeriod{Strategy: "Count", Unit: "Days", QuantityToKeep: 5},
		Phases:                 []*Phase{{Name: "Test", ManualEnvironments: []string{"TestEnvironments"}}},
	}, "Change lifecycle")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPut, requests[0].Method)
	assert.Equal(t, "/api/platformhub/main/projecttemplates/web-service/lifecycles/fast-track", requests[0].URI)
	assert.JSONEq(t, `{
	  "GitRef": "main",
	  "TemplateSlug": "web-service",
	  "LifecycleSlug": "fast-track",
	  "Name": "Fast track",
	  "ReleaseRetentionPolicy": { "Strategy": "Count", "Unit": "Days", "QuantityToKeep": 5, "ShouldKeepForever": false },
	  "Phases": [
	    {
	      "Name": "Test",
	      "AutomaticEnvironments": [],
	      "ManualEnvironments": ["TestEnvironments"],
	      "MinimumEnvironmentsBeforePromotion": 0,
	      "IsOptionalPhase": false,
	      "IsPriorityPhase": false
	    }
	  ],
	  "ChangeDescription": "Change lifecycle"
	}`, requests[0].Body)
}

func TestUpdateLifecycleInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := UpdateLifecycle(client, &Lifecycle{GitRef: "main", ProjectTemplateSlug: "web-service", Name: "Fast track"}, "")
	assert.ErrorContains(t, err, "Slug")
}

func TestDeleteLifecycle(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{}`)

	require.NoError(t, DeleteLifecycle(client, "main", "web-service", "fast-track", "Remove lifecycle"))

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodDelete, requests[0].Method)
	assert.Equal(t, "/api/platformhub/main/projecttemplates/web-service/lifecycles/fast-track?changeDescription=Remove%20lifecycle", requests[0].URI)
}

func TestDeleteLifecycleInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	assert.ErrorContains(t, DeleteLifecycle(client, "", "web-service", "fast-track", ""), "gitRef")
}
