package platformhubprojecttemplates

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
)

// variableSetResponse is shaped like the server's ProjectTemplateVariableSetResource.
const variableSetResponse = `{
  "ProjectTemplateSlug": "web-service",
  "Version": 0,
  "Variables": [
    {
      "Id": "Colour-1",
      "Name": "Colour",
      "Value": "blue",
      "Description": "The colour",
      "Scope": { "EnvironmentParameter": ["Environments"] },
      "Type": "String"
    }
  ]
}`

const sensitiveVariableSetResponse = `{
  "ProjectTemplateSlug": "web-service",
  "Version": 3,
  "Variables": [
    {
      "Id": "9728cbd5-beaa-4e04-9805-6efdba78bde6",
      "Name": "Password",
      "Value": null,
      "Description": null,
      "Scope": {},
      "Type": "Sensitive"
    }
  ]
}`

func TestGetVariableSet(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, variableSetResponse)

	variableSet, err := GetVariableSet(client, "refs/heads/main", "web-service")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/projecttemplates/web-service/variables", requests[0].URI)
	assert.Equal(t, "web-service", variableSet.ProjectTemplateSlug)
	assert.Equal(t, []*Variable{{
		ID:          "Colour-1",
		Name:        "Colour",
		Value:       "blue",
		Description: "The colour",
		Scope:       map[string][]string{ScopeFieldEnvironmentParameter: {"Environments"}},
		Type:        "String",
	}}, variableSet.Variables)
}

func TestGetVariableSetInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := GetVariableSet(client, "", "web-service")
	assert.ErrorContains(t, err, "gitRef")

	_, err = GetVariableSet(client, "main", "")
	assert.ErrorContains(t, err, "slug")
}

func TestUpdateVariableSet(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, variableSetResponse)

	updated, err := UpdateVariableSet(client, "main", &VariableSet{
		ProjectTemplateSlug: "web-service",
		Variables: []*Variable{
			{Name: "Colour", Value: "blue", Scope: map[string][]string{ScopeFieldEnvironmentParameter: {"Environments"}}},
			{Name: "Size", Value: "large"},
			nil,
		},
	}, "Change variables")
	require.NoError(t, err)
	assert.Len(t, updated.Variables, 1)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPut, requests[0].Method)
	assert.Equal(t, "/api/platformhub/main/projecttemplates/web-service/variables", requests[0].URI)
	assert.JSONEq(t, `{
	  "GitRef": "main",
	  "TemplateSlug": "web-service",
	  "ChangeDescription": "Change variables",
	  "Variables": [
	    { "Name": "Colour", "Value": "blue", "Scope": { "EnvironmentParameter": ["Environments"] } },
	    { "Name": "Size", "Value": "large", "Scope": {} }
	  ]
	}`, requests[0].Body)
}

func TestUpdateVariableSetInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := UpdateVariableSet(client, "", &VariableSet{ProjectTemplateSlug: "web-service"}, "")
	assert.ErrorContains(t, err, "gitRef")

	_, err = UpdateVariableSet(client, "main", nil, "")
	assert.ErrorContains(t, err, "variableSet")

	_, err = UpdateVariableSet(client, "main", &VariableSet{}, "")
	assert.ErrorContains(t, err, "ProjectTemplateSlug")
}

func TestGetSensitiveVariableSet(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, sensitiveVariableSetResponse)

	variableSet, err := GetSensitiveVariableSet(client, "web-service")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/projecttemplates/web-service/variables/sensitive", requests[0].URI)
	assert.Equal(t, int32(3), variableSet.Version)
	require.Len(t, variableSet.Variables, 1)
	assert.Equal(t, VariableTypeSensitive, variableSet.Variables[0].Type)
	assert.Empty(t, variableSet.Variables[0].Value)
}

func TestUpdateSensitiveVariableSet(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, sensitiveVariableSetResponse)

	_, err := UpdateSensitiveVariableSet(client, &VariableSet{
		ProjectTemplateSlug: "web-service",
		Version:             3,
		Variables: []*Variable{
			{ID: "9728cbd5-beaa-4e04-9805-6efdba78bde6", Name: "Password", Value: "secret", Type: VariableTypeSensitive},
		},
	})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPut, requests[0].Method)
	assert.Equal(t, "/api/platformhub/projecttemplates/web-service/variables/sensitive", requests[0].URI)
	assert.JSONEq(t, `{
	  "TemplateSlug": "web-service",
	  "Version": 3,
	  "Variables": [
	    { "Id": "9728cbd5-beaa-4e04-9805-6efdba78bde6", "Name": "Password", "Value": "secret", "Scope": {}, "Type": "Sensitive" }
	  ]
	}`, requests[0].Body)
}

func TestSensitiveVariableSetInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := GetSensitiveVariableSet(client, "")
	assert.ErrorContains(t, err, "slug")

	_, err = UpdateSensitiveVariableSet(client, nil)
	assert.ErrorContains(t, err, "variableSet")
}
