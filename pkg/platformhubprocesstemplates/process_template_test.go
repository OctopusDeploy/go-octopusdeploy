package platformhubprocesstemplates

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/deployments"
)

// processTemplateResponse is shaped like the server's ProcessTemplateResource.
const processTemplateResponse = `{
  "Id": "refs/heads/main|deploy-web",
  "Name": "Deploy web",
  "GitRef": "refs/heads/main",
  "Slug": "deploy-web",
  "Description": "Deploys the web app",
  "Icon": { "Id": "rocket", "Color": "#3CA4F3" },
  "Steps": [
    {
      "Id": "6b3a6c0a-8f53-4d0a-9a35-2f6f0a0b7c11",
      "Name": "Run a script",
      "Slug": "run-a-script",
      "Type": "Step",
      "PackageRequirement": "LetOctopusDecide",
      "Properties": { "Octopus.Action.TargetRoles": "web" },
      "Condition": "Success",
      "StartTrigger": "StartAfterPrevious",
      "Actions": [
        {
          "Id": "c3f1d6a2-0d4b-4e7e-8a51-5b1b0e2f9d22",
          "Name": "Run a script",
          "Slug": "run-a-script",
          "ActionType": "Octopus.Script",
          "IsDisabled": false,
          "IsRequired": true,
          "WorkerPoolId": "",
          "Environments": [],
          "ExcludedEnvironments": [],
          "Channels": [],
          "TenantTags": [],
          "Packages": [],
          "GitDependencies": [],
          "Condition": "Success",
          "Properties": {
            "Octopus.Action.Script.ScriptSource": "Inline",
            "Octopus.Action.Script.Syntax": "Bash",
            "Octopus.Action.Script.ScriptBody": "echo #{Greeting}"
          }
        }
      ]
    }
  ],
  "Parameters": [
    {
      "Name": "Greeting",
      "Label": "Greeting",
      "HelpText": "What to say",
      "IsOptional": false,
      "DisplaySettings": { "Octopus.ControlType": "SingleLineText" },
      "Values": [
        { "Value": "hello", "Scope": {} },
        { "Value": "hi", "Scope": { "Environment": ["Environments-1"] } }
      ],
      "HasUnresolvedSensitiveDefault": false
    },
    {
      "Name": "Token",
      "Label": "Token",
      "HelpText": "",
      "IsOptional": true,
      "DisplaySettings": { "Octopus.ControlType": "Sensitive" },
      "Values": [
        { "Value": { "HasValue": true, "NewValue": null, "Hint": null }, "Scope": {} }
      ],
      "HasUnresolvedSensitiveDefault": true
    }
  ]
}`

func TestProcessTemplateUnmarshal(t *testing.T) {
	var processTemplate ProcessTemplate
	require.NoError(t, json.Unmarshal([]byte(processTemplateResponse), &processTemplate))

	assert.Equal(t, "refs/heads/main|deploy-web", processTemplate.ID)
	assert.Equal(t, "Deploy web", processTemplate.Name)
	assert.Equal(t, "refs/heads/main", processTemplate.GitRef)
	assert.Equal(t, "deploy-web", processTemplate.Slug)
	assert.Equal(t, "Deploys the web app", processTemplate.Description)
	assert.Equal(t, &Icon{ID: "rocket", Color: "#3CA4F3"}, processTemplate.Icon)

	require.Len(t, processTemplate.Steps, 1)
	step := processTemplate.Steps[0]
	assert.Equal(t, "6b3a6c0a-8f53-4d0a-9a35-2f6f0a0b7c11", step.GetID())
	assert.Equal(t, "Run a script", step.Name)
	assert.Equal(t, "run-a-script", step.Slug)
	assert.Equal(t, deployments.DeploymentStepStartTrigger("StartAfterPrevious"), step.StartTrigger)
	assert.Equal(t, "web", step.Properties["Octopus.Action.TargetRoles"].Value)

	require.Len(t, step.Actions, 1)
	action := step.Actions[0]
	assert.Equal(t, "Octopus.Script", action.ActionType)
	assert.Equal(t, "run-a-script", action.Slug)
	assert.True(t, action.IsRequired)
	assert.Equal(t, "echo #{Greeting}", action.Properties["Octopus.Action.Script.ScriptBody"].Value)

	require.Len(t, processTemplate.Parameters, 2)
	greeting := processTemplate.Parameters[0]
	assert.Equal(t, "Greeting", greeting.Name)
	assert.Equal(t, "What to say", greeting.HelpText)
	assert.Equal(t, map[string]string{"Octopus.ControlType": "SingleLineText"}, greeting.DisplaySettings)
	require.Len(t, greeting.Values, 2)
	assert.Equal(t, "hello", greeting.Values[0].Value.Value)
	assert.Empty(t, greeting.Values[0].Scope)
	assert.Equal(t, map[string][]string{"Environment": {"Environments-1"}}, greeting.Values[1].Scope)

	token := processTemplate.Parameters[1]
	assert.True(t, token.IsOptional)
	assert.True(t, token.HasUnresolvedSensitiveDefault)
	require.Len(t, token.Values, 1)
	assert.True(t, token.Values[0].Value.IsSensitive)
	require.NotNil(t, token.Values[0].Value.SensitiveValue)
	assert.True(t, token.Values[0].Value.SensitiveValue.HasValue)
}

func TestProcessTemplateVersionUnmarshal(t *testing.T) {
	payload := `{
	  "Id": "ProcessTemplateVersions-7",
	  "Name": "Deploy web",
	  "Slug": "deploy-web",
	  "Description": "Deploys the web app",
	  "GitRef": "refs/heads/main",
	  "GitCommit": "0f6c2b1d9a8e7f6c5b4a39281706f5e4d3c2b1a0",
	  "Version": "1.2.0-beta.1",
	  "Steps": [ { "Name": "Run a script", "Slug": "run-a-script", "Actions": [] } ],
	  "Parameters": [],
	  "Icon": null,
	  "PublishedDate": "2026-12-03T01:02:03.456+00:00",
	  "IsPreRelease": true
	}`

	var version ProcessTemplateVersion
	require.NoError(t, json.Unmarshal([]byte(payload), &version))

	assert.Equal(t, "ProcessTemplateVersions-7", version.ID)
	assert.Equal(t, "deploy-web", version.Slug)
	assert.Equal(t, "0f6c2b1d9a8e7f6c5b4a39281706f5e4d3c2b1a0", version.GitCommit)
	assert.Equal(t, "1.2.0-beta.1", version.Version)
	assert.True(t, version.IsPreRelease)
	assert.Nil(t, version.Icon)
	assert.Equal(t, time.Date(2026, 12, 3, 1, 2, 3, 456000000, time.UTC), version.PublishedDate.UTC())
	require.Len(t, version.Steps, 1)
	assert.Equal(t, "run-a-script", version.Steps[0].Slug)
	assert.Empty(t, version.Parameters)
}

func TestModifyCommandMarshal(t *testing.T) {
	step := NewStep("Run a script")
	step.Slug = "run-a-script"
	action := deployments.NewDeploymentAction("Run a script", "Octopus.Script")
	action.Properties["Octopus.Action.Script.ScriptBody"] = core.NewPropertyValue("echo hi", false)
	step.Actions = append(step.Actions, action)

	processTemplate := &ProcessTemplate{
		ID:          "refs/heads/main|deploy-web",
		GitRef:      "refs/heads/main",
		Slug:        "deploy-web",
		Name:        "Deploy web",
		Description: "Deploys the web app",
		Icon:        &Icon{ID: "rocket", Color: "#3CA4F3"},
		Steps:       []*Step{step},
		Parameters: []*Parameter{
			{
				Name:  "Token",
				Label: "Token",
				Values: []*ParameterValue{
					{Value: core.NewPropertyValue("secret", true)},
				},
				HasUnresolvedSensitiveDefault: true,
			},
		},
	}

	body, err := json.Marshal(newModifyCommand(processTemplate, "Update template"))
	require.NoError(t, err)

	var sent map[string]any
	require.NoError(t, json.Unmarshal(body, &sent))

	assert.Equal(t, "deploy-web", sent["Slug"])
	assert.Equal(t, "refs/heads/main", sent["GitRef"])
	assert.Equal(t, "Deploy web", sent["Name"])
	assert.Equal(t, "Deploys the web app", sent["Description"])
	assert.Equal(t, "Update template", sent["ChangeDescription"])
	assert.Equal(t, map[string]any{"Id": "rocket", "Color": "#3CA4F3"}, sent["Icon"])
	assert.NotContains(t, sent, "Id")

	steps := sent["Steps"].([]any)
	require.Len(t, steps, 1)
	sentStep := steps[0].(map[string]any)
	assert.Equal(t, "Run a script", sentStep["Name"])
	assert.Equal(t, "run-a-script", sentStep["Slug"])
	assert.Equal(t, "StartAfterPrevious", sentStep["StartTrigger"])
	sentAction := sentStep["Actions"].([]any)[0].(map[string]any)
	assert.Equal(t, "Octopus.Script", sentAction["ActionType"])
	assert.Equal(t, map[string]any{"Octopus.Action.Script.ScriptBody": "echo hi"}, sentAction["Properties"])

	parameters := sent["Parameters"].([]any)
	require.Len(t, parameters, 1)
	parameter := parameters[0].(map[string]any)
	assert.Equal(t, map[string]any{}, parameter["DisplaySettings"])
	assert.Equal(t, true, parameter["HasUnresolvedSensitiveDefault"])
	value := parameter["Values"].([]any)[0].(map[string]any)
	assert.Equal(t, map[string]any{"HasValue": true, "NewValue": "secret", "Hint": nil}, value["Value"])
	assert.Equal(t, map[string]any{}, value["Scope"])
}

func TestModifyCommandMarshalSendsEmptyCollections(t *testing.T) {
	body, err := json.Marshal(newModifyCommand(&ProcessTemplate{GitRef: "main", Slug: "empty", Name: "Empty"}, ""))
	require.NoError(t, err)

	assert.JSONEq(t, `{"Slug":"empty","GitRef":"main","Name":"Empty","Steps":[],"Parameters":[]}`, string(body))
}
