package platformhubprojecttemplates

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/deployments"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprocesstemplates"
)

// deploymentProcessResponse is shaped like the server's
// ProjectTemplateDeploymentProcessResource with a step and a slot.
const deploymentProcessResponse = `{
  "Id": "web-service",
  "ProjectTemplateSlug": "web-service",
  "GitRef": "refs/heads/main",
  "Steps": [
    {
      "Type": "Step",
      "PackageRequirement": "LetOctopusDecide",
      "Properties": {},
      "Condition": "Success",
      "StartTrigger": "StartAfterPrevious",
      "Actions": [
        {
          "Id": "c981b872-9f9d-45ad-8e3d-daa148ce2d05",
          "Name": "Say hi",
          "Slug": "say-hi",
          "ActionType": "Octopus.Script",
          "IsDisabled": false,
          "WorkerPoolVariable": "Pool",
          "Properties": { "Octopus.Action.Script.ScriptBody": "echo hi" },
          "Links": {}
        }
      ],
      "Name": "Say hi",
      "Id": "d83651ba-22c8-411a-bac7-77b6c798de5e",
      "Slug": "say-hi"
    },
    {
      "Type": "Slot",
      "Description": "Project steps",
      "Name": "App steps",
      "Id": "app-steps",
      "Slug": "app-steps"
    }
  ],
  "Links": {}
}`

func TestGetDeploymentProcess(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, deploymentProcessResponse)

	process, err := GetDeploymentProcess(client, "refs/heads/main", "web-service")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/projecttemplates/web-service/deploymentprocess", requests[0].URI)

	assert.Equal(t, "web-service", process.ID)
	assert.Equal(t, "web-service", process.ProjectTemplateSlug)
	assert.Equal(t, "refs/heads/main", process.GitRef)
	require.Len(t, process.Steps, 2)

	step := process.Steps[0]
	assert.False(t, step.IsSlot())
	assert.Equal(t, ProcessElementTypeStep, step.Type)
	assert.Equal(t, "Say hi", step.Name)
	assert.Equal(t, "say-hi", step.Slug)
	assert.Equal(t, "d83651ba-22c8-411a-bac7-77b6c798de5e", step.ID)
	assert.Equal(t, deployments.DeploymentStepStartTrigger("StartAfterPrevious"), step.StartTrigger)
	require.Len(t, step.Actions, 1)
	assert.Equal(t, "Octopus.Script", step.Actions[0].ActionType)
	assert.Equal(t, "Pool", step.Actions[0].WorkerPoolVariable)

	slot := process.Steps[1]
	assert.True(t, slot.IsSlot())
	assert.Equal(t, "App steps", slot.Name)
	assert.Equal(t, "app-steps", slot.Slug)
	assert.Equal(t, "Project steps", slot.Description)
	assert.Empty(t, slot.Actions)
}

func TestGetResolvedDeploymentProcess(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, deploymentProcessResponse)

	process, err := GetResolvedDeploymentProcess(client, "main", "web-service")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/main/projecttemplates/web-service/deploymentprocess/resolved", requests[0].URI)
	assert.Len(t, process.Steps, 2)
}

func TestGetDeploymentProcessInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := GetDeploymentProcess(client, "", "web-service")
	assert.ErrorContains(t, err, "gitRef")

	_, err = GetResolvedDeploymentProcess(client, "main", "")
	assert.ErrorContains(t, err, "slug")
}

func TestUpdateDeploymentProcess(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, deploymentProcessResponse)

	action := deployments.NewDeploymentAction("Say hi", "Octopus.Script")
	action.WorkerPoolVariable = "Pool"
	action.Properties["Octopus.Action.Script.ScriptBody"] = core.NewPropertyValue("echo hi", false)
	step := platformhubprocesstemplates.NewStep("Say hi")
	step.Actions = []*deployments.DeploymentAction{action}

	updated, err := UpdateDeploymentProcess(client, &DeploymentProcess{
		ProjectTemplateSlug: "web-service",
		GitRef:              "main",
		Steps: []*ProcessElement{
			NewStepElement(step),
			NewSlotElement("App steps", "app-steps", "Project steps"),
		},
	}, "Change process")
	require.NoError(t, err)
	assert.Len(t, updated.Steps, 2)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPut, requests[0].Method)
	assert.Equal(t, "/api/platformhub/main/projecttemplates/web-service/deploymentprocess", requests[0].URI)
	assert.JSONEq(t, `{
	  "Slug": "web-service",
	  "GitRef": "main",
	  "ChangeDescription": "Change process",
	  "Steps": [
	    {
	      "Type": "Step",
	      "Name": "Say hi",
	      "Condition": "Success",
	      "PackageRequirement": "LetOctopusDecide",
	      "StartTrigger": "StartAfterPrevious",
	      "Actions": [
	        {
	          "ActionType": "Octopus.Script",
	          "Name": "Say hi",
	          "CanBeUsedForProjectVersioning": false,
	          "IsDisabled": false,
	          "IsRequired": false,
	          "WorkerPoolVariable": "Pool",
	          "Properties": { "Octopus.Action.Script.ScriptBody": "echo hi" }
	        }
	      ]
	    },
	    {
	      "Type": "Slot",
	      "Name": "App steps",
	      "Slug": "app-steps",
	      "Description": "Project steps"
	    }
	  ]
	}`, requests[0].Body)
}

func TestUpdateDeploymentProcessSendsEmptySteps(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, deploymentProcessResponse)

	_, err := UpdateDeploymentProcess(client, &DeploymentProcess{ProjectTemplateSlug: "web-service", GitRef: "main"}, "")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.JSONEq(t, `{"Slug":"web-service","GitRef":"main","Steps":[]}`, requests[0].Body)
}

func TestUpdateDeploymentProcessInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := UpdateDeploymentProcess(client, nil, "")
	assert.ErrorContains(t, err, "deploymentProcess")

	_, err = UpdateDeploymentProcess(client, &DeploymentProcess{ProjectTemplateSlug: "web-service"}, "")
	assert.ErrorContains(t, err, "GitRef")

	_, err = UpdateDeploymentProcess(client, &DeploymentProcess{GitRef: "main"}, "")
	assert.ErrorContains(t, err, "ProjectTemplateSlug")
}

func TestNewStepElementWithoutStep(t *testing.T) {
	element := NewStepElement(nil)
	assert.Equal(t, ProcessElementTypeStep, element.Type)
	assert.False(t, element.IsSlot())
}
