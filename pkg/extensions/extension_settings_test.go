package extensions_test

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

func TestExtensionSettingsMarshalJSON(t *testing.T) {
	extensionSettings := []extensions.ExtensionSettings{}

	jsmConnectionID := internal.GetRandomName()
	jsmChangeControlled := false
	serviceDeskProjectName := internal.GetRandomName()
	jiraServiceManagementExtensionSettings := projects.NewJiraServiceManagementExtensionSettings(jsmConnectionID, jsmChangeControlled, serviceDeskProjectName)

	extensionSettings = append(extensionSettings, jiraServiceManagementExtensionSettings)

	serviceNowConnectionID := internal.GetRandomName()
	serviceNowChangeControlled := false
	standardChangeTemplateName := internal.GetRandomName()
	isStateAutomaticallyTransitioned := false
	serviceNowExtensionSettings := projects.NewServiceNowExtensionSettings(serviceNowConnectionID, serviceNowChangeControlled, standardChangeTemplateName, isStateAutomaticallyTransitioned)

	extensionSettings = append(extensionSettings, serviceNowExtensionSettings)

	serviceNowExtensionSettingsAsJSON, err := json.Marshal(extensionSettings)
	require.NoError(t, err)
	require.NotNil(t, serviceNowExtensionSettingsAsJSON)

	expectedJson := fmt.Sprintf(`[
		{
			"ExtensionId": "%s",
			"Values": {
				"JsmChangeControlled": %v,
				"JsmConnectionId": "%s",
				"JsmRunbookIds": [],
				"ServiceDeskProjectName": "%s"
			}
		},
		{
			"ExtensionId": "%s",
			"Values": {
				"AutomaticStateTransition": %v,
				"AutomaticStateTransitionTarget": "None",
				"ServiceNowRunbookIds": [],
				"ServiceNowChangeControlled": %v,
				"ServiceNowConnectionId": "%s",
				"StandardChangeTemplateName": "%s"
			}
		}
	]`,
		extensions.JiraServiceManagementExtensionID,
		jsmChangeControlled,
		jsmConnectionID,
		serviceDeskProjectName,
		extensions.ServiceNowExtensionID,
		isStateAutomaticallyTransitioned,
		serviceNowChangeControlled,
		serviceNowConnectionID,
		standardChangeTemplateName,
	)

	jsonassert.New(t).Assertf(expectedJson, "%s", string(serviceNowExtensionSettingsAsJSON))
}
