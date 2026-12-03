package triggers_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/actions"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/filters"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/packages"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/projects"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/triggers"
)

func TestDeployLatestReleaseToEnvironmentActionJson(t *testing.T) {
	t.Run("serialize", func(t *testing.T) {
		action := actions.NewDeployLatestReleaseToEnvironmentAction("Environments-1", true, "")
		action.Channel = "Channels-1"
		action.Tenants = []string{"Tenants-1"}

		data, err := json.Marshal(action)
		require.NoError(t, err)
		assert.JSONEq(t, `{
			"EnvironmentId": "Environments-1",
			"ShouldRedeployWhenReleaseIsCurrent": true,
			"Variables": "",
			"ChannelId": "Channels-1",
			"TenantIds": ["Tenants-1"],
			"ActionType": "DeployLatestReleaseToEnvironment"
		}`, string(data))
	})

	t.Run("deserialize a trigger from the server", func(t *testing.T) {
		data := []byte(`{
			"Id": "ProjectTriggers-1",
			"Name": "Nightly",
			"ProjectId": "Projects-1",
			"IsDisabled": false,
			"Filter": {
				"FilterType": "CronExpressionSchedule",
				"CronExpression": "0 0 2 * * *",
				"Timezone": "UTC",
				"Id": null,
				"Links": {}
			},
			"Action": {
				"ActionType": "DeployLatestReleaseToEnvironment",
				"Variables": null,
				"EnvironmentId": "Environments-1",
				"ShouldRedeployWhenReleaseIsCurrent": false,
				"ChannelId": "Channels-1",
				"TenantIds": ["Tenants-1"],
				"TenantTags": ["Region/East"],
				"Id": null,
				"LastModifiedOn": null,
				"LastModifiedBy": null,
				"Links": {}
			},
			"SpaceId": "Spaces-1",
			"Description": "",
			"Links": {}
		}`)

		var projectTrigger triggers.ProjectTrigger
		require.NoError(t, json.Unmarshal(data, &projectTrigger))

		action, ok := projectTrigger.Action.(*actions.DeployLatestReleaseToEnvironmentAction)
		require.True(t, ok, "expected a DeployLatestReleaseToEnvironmentAction, got %T", projectTrigger.Action)
		assert.Equal(t, actions.DeployLatestReleaseToEnvironment, action.GetActionType())
		assert.Equal(t, "Environments-1", action.Environment)
		assert.False(t, action.ShouldRedeploy)
		assert.Empty(t, action.Variables)
		assert.Equal(t, "Channels-1", action.Channel)
		assert.Equal(t, []string{"Tenants-1"}, action.Tenants)
		assert.Equal(t, []string{"Region/East"}, action.TenantTags)
	})

	t.Run("round trip through a project trigger", func(t *testing.T) {
		project := projects.NewProject("project", "Lifecycles-1", "ProjectGroups-1")
		project.SetID("Projects-1")
		action := actions.NewDeployLatestReleaseToEnvironmentAction("Environments-1", true, "variables")
		filter := filters.NewCronScheduledTriggerFilter("0 0 2 * * *", "UTC")
		projectTrigger := triggers.NewProjectTrigger("trigger", "", false, project, action, filter)

		data, err := json.Marshal(projectTrigger)
		require.NoError(t, err)

		var output triggers.ProjectTrigger
		require.NoError(t, json.Unmarshal(data, &output))
		readAction, ok := output.Action.(*actions.DeployLatestReleaseToEnvironmentAction)
		require.True(t, ok, "expected a DeployLatestReleaseToEnvironmentAction, got %T", output.Action)
		assert.Equal(t, actions.DeployLatestReleaseToEnvironment, readAction.GetActionType())
		assert.Equal(t, "Environments-1", readAction.Environment)
		assert.True(t, readAction.ShouldRedeploy)
		assert.Equal(t, "variables", readAction.Variables)
	})
}

func TestArcFeedTriggerFilterJson(t *testing.T) {
	data := []byte(`{
		"Id": "built-in-feed",
		"Name": "Built-in Feed Trigger",
		"ProjectId": "Projects-1",
		"IsDisabled": false,
		"Filter": {
			"FilterType": "ArcFeedFilter",
			"Packages": [
				{"DeploymentAction": "Deploy a Package", "PackageReference": ""}
			],
			"Id": null,
			"Links": {}
		},
		"Action": {
			"ActionType": "CreateRelease",
			"ChannelId": "Channels-1",
			"Id": null,
			"Links": {}
		},
		"SpaceId": "Spaces-1",
		"Links": {}
	}`)

	var projectTrigger triggers.ProjectTrigger
	require.NoError(t, json.Unmarshal(data, &projectTrigger))

	filter, ok := projectTrigger.Filter.(*filters.ArcFeedTriggerFilter)
	require.True(t, ok, "expected an ArcFeedTriggerFilter, got %T", projectTrigger.Filter)
	assert.Equal(t, filters.ArcFeedFilter, filter.GetFilterType())
	assert.Equal(t, []packages.DeploymentActionPackage{{DeploymentAction: "Deploy a Package"}}, filter.Packages)

	serialized, err := json.Marshal(filters.NewArcFeedTriggerFilter(filter.Packages))
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"Packages": [{"DeploymentAction": "Deploy a Package"}],
		"FilterType": "ArcFeedFilter"
	}`, string(serialized))
}

func TestDaysPerWeekScheduledTriggerFilterJson(t *testing.T) {
	data := []byte(`{
		"FilterType": "DaysPerWeekSchedule",
		"Monday": true,
		"Tuesday": false,
		"Wednesday": true,
		"Thursday": false,
		"Friday": true,
		"Saturday": false,
		"Sunday": false,
		"StartTime": "2022-09-13T09:00:00.000",
		"RunType": "ScheduledTime",
		"Interval": "OnceDaily",
		"HourInterval": null,
		"MinuteInterval": null,
		"Timezone": "UTC",
		"Id": null,
		"Links": {}
	}`)
	raw := json.RawMessage(data)

	filter, err := filters.FromJson(&raw)
	require.NoError(t, err)

	daysPerWeek, ok := filter.(*filters.DaysPerWeekScheduledTriggerFilter)
	require.True(t, ok, "expected a DaysPerWeekScheduledTriggerFilter, got %T", filter)
	assert.Equal(t, filters.DaysPerWeekSchedule, daysPerWeek.GetFilterType())
	assert.True(t, daysPerWeek.Monday)
	assert.False(t, daysPerWeek.Tuesday)
	assert.True(t, daysPerWeek.Wednesday)
	assert.True(t, daysPerWeek.Friday)
	assert.False(t, daysPerWeek.Sunday)
	assert.Equal(t, filters.ScheduledTime, daysPerWeek.RunType)
	assert.Equal(t, filters.OnceDaily, daysPerWeek.Interval)
	assert.Equal(t, "UTC", daysPerWeek.TimeZone)
	assert.Equal(t, time.Date(2022, 9, 13, 9, 0, 0, 0, time.UTC), daysPerWeek.Start)

	newFilter := filters.NewDaysPerWeekScheduledTriggerFilter(time.Date(2022, 9, 13, 9, 0, 0, 0, time.UTC))
	assert.Equal(t, filters.DaysPerWeekSchedule, newFilter.GetFilterType())
}

func TestProjectTriggerSerializesEmptyDescription(t *testing.T) {
	project := projects.NewProject("project", "Lifecycles-1", "ProjectGroups-1")
	action := actions.NewAutoDeployAction(false)
	filter := filters.NewCronScheduledTriggerFilter("0 0 2 * * *", "UTC")
	projectTrigger := triggers.NewProjectTrigger("trigger", "", false, project, action, filter)

	data, err := json.Marshal(projectTrigger)
	require.NoError(t, err)

	// the server leaves the description unchanged when it is missing, so an
	// empty one must be sent to clear it
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &fields))
	require.Contains(t, fields, "Description")
	assert.JSONEq(t, `""`, string(fields["Description"]))
}
