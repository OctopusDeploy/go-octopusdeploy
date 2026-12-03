package deployments_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/deployments"
)

func TestDeploymentActionVariableScopes(t *testing.T) {
	// Shaped like an action in a Platform Hub process template.
	payload := `{
	  "Id": "4116df4c-f4f5-41df-92df-61fe4ec254a0",
	  "Name": "Say hello",
	  "Slug": "say-hello",
	  "ActionType": "Octopus.Script",
	  "IsDisabled": false,
	  "CanBeUsedForProjectVersioning": false,
	  "IsRequired": false,
	  "WorkerPoolId": null,
	  "WorkerPoolVariable": "Pool",
	  "Environments": [],
	  "EnvironmentsVariable": null,
	  "EnvironmentsVariables": ["DeployTo"],
	  "ExcludedEnvironments": [],
	  "ExcludedEnvironmentsVariable": "SkipIn",
	  "ExcludedEnvironmentsVariables": [],
	  "Channels": [],
	  "ChannelsVariable": "OnlyIn",
	  "TenantTags": [],
	  "TenantTagsVariable": null,
	  "TenantTagsVariables": ["Tags"],
	  "Properties": {}
	}`

	var action deployments.DeploymentAction
	require.NoError(t, json.Unmarshal([]byte(payload), &action))

	assert.Equal(t, "Pool", action.WorkerPoolVariable)
	assert.Empty(t, action.EnvironmentsVariable)
	assert.Equal(t, []string{"DeployTo"}, action.EnvironmentsVariables)
	assert.Equal(t, "SkipIn", action.ExcludedEnvironmentsVariable)
	assert.Empty(t, action.ExcludedEnvironmentsVariables)
	assert.Equal(t, "OnlyIn", action.ChannelsVariable)
	assert.Empty(t, action.TenantTagsVariable)
	assert.Equal(t, []string{"Tags"}, action.TenantTagsVariables)

	body, err := json.Marshal(action)
	require.NoError(t, err)

	var sent map[string]any
	require.NoError(t, json.Unmarshal(body, &sent))
	assert.Equal(t, []any{"DeployTo"}, sent["EnvironmentsVariables"])
	assert.Equal(t, "SkipIn", sent["ExcludedEnvironmentsVariable"])
	assert.Equal(t, "OnlyIn", sent["ChannelsVariable"])
	assert.Equal(t, []any{"Tags"}, sent["TenantTagsVariables"])
	assert.NotContains(t, sent, "EnvironmentsVariable")
	assert.NotContains(t, sent, "ExcludedEnvironmentsVariables")
	assert.NotContains(t, sent, "TenantTagsVariable")
}

func TestDeploymentActionOmitsUnsetVariableScopes(t *testing.T) {
	body, err := json.Marshal(deployments.NewDeploymentAction("Run", "Octopus.Script"))
	require.NoError(t, err)

	assert.JSONEq(t, `{"ActionType":"Octopus.Script","CanBeUsedForProjectVersioning":false,"IsDisabled":false,"IsRequired":false,"Name":"Run"}`, string(body))
}
