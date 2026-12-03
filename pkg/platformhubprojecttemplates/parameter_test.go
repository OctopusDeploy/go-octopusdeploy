package platformhubprojecttemplates

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
)

// parameterSetResponse is shaped like the server's ProjectTemplateParameterSetResource.
const parameterSetResponse = `{
  "ProjectTemplateSlug": "web-service",
  "Parameters": [
    {
      "Name": "Greeting",
      "Label": "Greeting",
      "HelpText": "What to say",
      "DisplaySettings": { "Octopus.ControlType": "SingleLineText" },
      "Values": [{ "Value": "hello", "Scope": {} }]
    },
    {
      "Name": "Environments",
      "Label": "Environments",
      "HelpText": null,
      "DisplaySettings": { "Octopus.ControlType": "Environments" },
      "Values": null
    }
  ]
}`

func TestGetParameterSet(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, parameterSetResponse)

	parameterSet, err := GetParameterSet(client, "refs/heads/main", "web-service")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/projecttemplates/web-service/parameters", requests[0].URI)

	assert.Equal(t, "web-service", parameterSet.ProjectTemplateSlug)
	require.Len(t, parameterSet.Parameters, 2)
	assert.Equal(t, &Parameter{
		Name:            "Greeting",
		Label:           "Greeting",
		HelpText:        "What to say",
		DisplaySettings: map[string]string{"Octopus.ControlType": "SingleLineText"},
		Values:          []*ParameterValue{{Value: "hello", Scope: map[string][]string{}}},
	}, parameterSet.Parameters[0])
	assert.Empty(t, parameterSet.Parameters[1].HelpText)
	assert.Nil(t, parameterSet.Parameters[1].Values)
}

func TestGetParameterSetInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := GetParameterSet(client, "", "web-service")
	assert.ErrorContains(t, err, "gitRef")

	_, err = GetParameterSet(client, "main", "")
	assert.ErrorContains(t, err, "slug")
}

func TestUpdateParameterSet(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, parameterSetResponse)

	updated, err := UpdateParameterSet(client, "main", &ParameterSet{
		ProjectTemplateSlug: "web-service",
		Parameters: []*Parameter{
			{
				Name:            "Greeting",
				Label:           "Greeting",
				DisplaySettings: map[string]string{"Octopus.ControlType": "SingleLineText"},
				Values:          []*ParameterValue{{Value: "hello"}, nil},
			},
			{Name: "Environments"},
			nil,
		},
	}, "Change parameters")
	require.NoError(t, err)
	assert.Len(t, updated.Parameters, 2)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPut, requests[0].Method)
	assert.Equal(t, "/api/platformhub/main/projecttemplates/web-service/parameters", requests[0].URI)
	assert.JSONEq(t, `{
	  "GitRef": "main",
	  "TemplateSlug": "web-service",
	  "ChangeDescription": "Change parameters",
	  "ParameterSet": {
	    "ProjectTemplateSlug": "web-service",
	    "Parameters": [
	      {
	        "Name": "Greeting",
	        "Label": "Greeting",
	        "DisplaySettings": { "Octopus.ControlType": "SingleLineText" },
	        "Values": [{ "Value": "hello", "Scope": {} }]
	      },
	      {
	        "Name": "Environments",
	        "DisplaySettings": {},
	        "Values": null
	      }
	    ]
	  }
	}`, requests[0].Body)
}

func TestUpdateParameterSetInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := UpdateParameterSet(client, "", &ParameterSet{ProjectTemplateSlug: "web-service"}, "")
	assert.ErrorContains(t, err, "gitRef")

	_, err = UpdateParameterSet(client, "main", nil, "")
	assert.ErrorContains(t, err, "parameterSet")

	_, err = UpdateParameterSet(client, "main", &ParameterSet{}, "")
	assert.ErrorContains(t, err, "ProjectTemplateSlug")
}
