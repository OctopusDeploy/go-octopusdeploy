package projects_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/kinbiko/jsonassert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/extensions"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/projects"
)

func TestNewJiraServiceManagementExtensionSettings(t *testing.T) {
	var connectionID string
	var isChangeControlled bool
	var serviceDeskProjectName string

	jiraServiceManagementExtensionSettings := projects.NewJiraServiceManagementExtensionSettings(connectionID, isChangeControlled, serviceDeskProjectName)
	require.NotNil(t, jiraServiceManagementExtensionSettings)
	require.Equal(t, connectionID, jiraServiceManagementExtensionSettings.ConnectionID())
	require.Equal(t, isChangeControlled, jiraServiceManagementExtensionSettings.IsChangeControlled())
	require.Equal(t, serviceDeskProjectName, jiraServiceManagementExtensionSettings.ServiceDeskProjectName)

	connectionID = internal.GetRandomName()
	isChangeControlled = false
	serviceDeskProjectName = internal.GetRandomName()

	jiraServiceManagementExtensionSettings = projects.NewJiraServiceManagementExtensionSettings(connectionID, isChangeControlled, serviceDeskProjectName)
	require.NotNil(t, jiraServiceManagementExtensionSettings)
	require.Equal(t, connectionID, jiraServiceManagementExtensionSettings.ConnectionID())
	require.Equal(t, isChangeControlled, jiraServiceManagementExtensionSettings.IsChangeControlled())
	require.Equal(t, serviceDeskProjectName, jiraServiceManagementExtensionSettings.ServiceDeskProjectName)
}

func TestJiraServiceManagementExtensionSettingsMarshalJSON(t *testing.T) {
	connectionID := internal.GetRandomName()
	isChangeControlled := false
	serviceDeskProjectName := internal.GetRandomName()
	jiraServiceManagementExtensionSettings := projects.NewJiraServiceManagementExtensionSettings(connectionID, isChangeControlled, serviceDeskProjectName)

	jiraServiceManagementExtensionSettingsAsJSON, err := json.Marshal(jiraServiceManagementExtensionSettings)
	require.NoError(t, err)
	require.NotNil(t, jiraServiceManagementExtensionSettingsAsJSON)

	expectedJson := fmt.Sprintf(`{
		"ExtensionId": "%s",
		"Values": {
			"JsmChangeControlled": %v,
			"JsmConnectionId": "%s",
			"JsmRunbookIds": [],
			"ServiceDeskProjectName": "%s"
		}
	}`, extensions.JiraServiceManagementExtensionID, isChangeControlled, connectionID, serviceDeskProjectName)

	jsonassert.New(t).Assertf(expectedJson, "%s", string(jiraServiceManagementExtensionSettingsAsJSON))
}

func TestJiraServiceManagementExtensionSettingsUnmarshalJSON(t *testing.T) {
	connectionID := internal.GetRandomName()
	isChangeControlled := false
	serviceDeskProjectName := internal.GetRandomName()

	inputJSON := fmt.Sprintf(`{
		"ExtensionId": "%s",
		"Values": {
			"JsmConnectionId": "%s",
			"JsmChangeControlled": %v,
			"ServiceDeskProjectName": "%s"
		}
	}`, extensions.JiraServiceManagementExtensionID, connectionID, isChangeControlled, serviceDeskProjectName)

	var j projects.JiraServiceManagementExtensionSettings
	err := json.Unmarshal([]byte(inputJSON), &j)
	require.NoError(t, err)
	require.NotNil(t, j)
	require.Equal(t, extensions.JiraServiceManagementExtensionID, j.ExtensionID())
	require.Equal(t, connectionID, j.ConnectionID())
	require.Equal(t, isChangeControlled, j.IsChangeControlled())
	require.Equal(t, serviceDeskProjectName, j.ServiceDeskProjectName)
}

func TestJiraServiceManagementExtensionSettingsUnmarshalJSONWithNullServiceDeskProjectName(t *testing.T) {
	connectionID := internal.GetRandomName()

	inputJSON := fmt.Sprintf(`{
		"ExtensionId": "%s",
		"Values": {
			"JsmConnectionId": "%s",
			"JsmChangeControlled": false,
			"ServiceDeskProjectName": null
		}
	}`, extensions.JiraServiceManagementExtensionID, connectionID)

	var j projects.JiraServiceManagementExtensionSettings
	err := json.Unmarshal([]byte(inputJSON), &j)
	require.NoError(t, err)
	require.Equal(t, connectionID, j.ConnectionID())
	require.False(t, j.IsChangeControlled())
	require.Empty(t, j.ServiceDeskProjectName)
}

func TestJiraServiceManagementExtensionSettingsUnmarshalJSONWithMissingServiceDeskProjectName(t *testing.T) {
	connectionID := internal.GetRandomName()

	inputJSON := fmt.Sprintf(`{
		"ExtensionId": "%s",
		"Values": {
			"JsmConnectionId": "%s",
			"JsmChangeControlled": false
		}
	}`, extensions.JiraServiceManagementExtensionID, connectionID)

	var j projects.JiraServiceManagementExtensionSettings
	err := json.Unmarshal([]byte(inputJSON), &j)
	require.NoError(t, err)
	require.Equal(t, connectionID, j.ConnectionID())
	require.False(t, j.IsChangeControlled())
	require.Empty(t, j.ServiceDeskProjectName)
}

// A project read from the server and saved again must keep every JSM value,
// including ones this client doesn't model. The server replaces all extension
// settings on update, so anything dropped here is lost (FD-1187).
func TestJiraServiceManagementExtensionSettingsRoundTripKeepsAllValues(t *testing.T) {
	inputJSON := fmt.Sprintf(`{
		"ExtensionId": "%s",
		"Values": {
			"JsmChangeControlled": true,
			"JsmConnectionId": "connection-1",
			"JsmRunbookIds": ["Runbooks-1", "Runbooks-2"],
			"ServiceDeskProjectName": "Service desk",
			"SomeFutureSetting": {"Nested": 1}
		}
	}`, extensions.JiraServiceManagementExtensionID)

	var jiraServiceManagementExtensionSettings projects.JiraServiceManagementExtensionSettings
	require.NoError(t, json.Unmarshal([]byte(inputJSON), &jiraServiceManagementExtensionSettings))
	require.Equal(t, []string{"Runbooks-1", "Runbooks-2"}, jiraServiceManagementExtensionSettings.RunbookIDs)

	outputJSON, err := json.Marshal(jiraServiceManagementExtensionSettings)
	require.NoError(t, err)

	jsonassert.New(t).Assertf(inputJSON, "%s", string(outputJSON))
}
