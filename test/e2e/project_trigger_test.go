package e2e

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/actions"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/client"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/environments"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/filters"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/lifecycles"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/projects"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/resources"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/triggers"
)

func AssertEqualProjectTriggers(t *testing.T, expected *triggers.ProjectTrigger, actual *triggers.ProjectTrigger) {
	// equality cannot be determined through a direct comparison (below)
	// because APIs like GetByPartialName do not include the fields,
	// LastModifiedBy and LastModifiedOn
	//
	// assert.EqualValues(expected, actual)
	//
	// this statement (above) is expected to succeed, but it fails due to these
	// missing fields

	// IResource
	assert.Equal(t, expected.GetID(), actual.GetID())
	assert.True(t, internal.IsLinksEqual(expected.GetLinks(), actual.GetLinks()))

	// ProjectTrigger
	assert.Equal(t, expected.Action, actual.Action)
	assert.Equal(t, expected.Description, actual.Description)
	assert.Equal(t, expected.Filter, actual.Filter)
	assert.Equal(t, expected.IsDisabled, actual.IsDisabled)
	assert.Equal(t, expected.Name, actual.Name)
	assert.Equal(t, expected.ProjectID, actual.ProjectID)
	assert.Equal(t, expected.SpaceID, actual.SpaceID)
}

func CreateTestProjectTrigger(t *testing.T, client *client.Client, project *projects.Project, environment *environments.Environment) *triggers.ProjectTrigger {
	require.NotNil(t, project)

	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, time.UTC)
	// days := []filters.Weekday{filters.Sunday, filters.Monday}

	action := actions.NewDeployLatestReleaseAction(environment.GetID(), createRandomBoolean(), []string{environment.GetID()}, "")
	// action := actions.NewDeployNewReleaseAction(environment.GetID(), "", nil)
	// filter := filters.NewDeploymentTargetFilter([]string{}, []string{}, []string{"MachineAvailableForDeployment"}, []string{})

	// OnceDailyScheduledTriggerFilter
	// filter := filters.NewOnceDailyScheduledTriggerFilter(days, start)

	filter := filters.NewOnceDailyScheduledTriggerFilter([]filters.Weekday{filters.Tuesday}, start)

	projectTrigger := triggers.NewProjectTrigger(internal.GetRandomName(), internal.GetRandomName(), createRandomBoolean(), project, action, filter)
	require.NotNil(t, projectTrigger)
	require.NoError(t, projectTrigger.Validate())

	createdProjectTrigger, err := client.ProjectTriggers.Add(projectTrigger)
	require.NoError(t, err)
	require.NotNil(t, createdProjectTrigger)
	require.NotEmpty(t, createdProjectTrigger.GetID())

	// verify the add operation was successful
	projectTriggerToCompare, err := client.ProjectTriggers.GetByID(createdProjectTrigger.GetID())
	require.NoError(t, err)
	require.NotNil(t, projectTriggerToCompare)
	AssertEqualProjectTriggers(t, createdProjectTrigger, projectTriggerToCompare)

	return createdProjectTrigger
}

func DeleteTestProjectTrigger(t *testing.T, client *client.Client, projectTrigger *triggers.ProjectTrigger) {
	require.NotNil(t, projectTrigger)

	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	err := client.ProjectTriggers.Delete(projectTrigger)
	assert.NoError(t, err)

	// verify the delete operation was successful
	deletedProjectTrigger, err := client.ProjectTriggers.GetByID(projectTrigger.GetID())
	assert.Error(t, err)
	assert.Nil(t, deletedProjectTrigger)
}

func UpdateTestProjectTrigger(t *testing.T, client *client.Client, projectTrigger *triggers.ProjectTrigger) *triggers.ProjectTrigger {
	require.NotNil(t, projectTrigger)

	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	projectTrigger, err := client.ProjectTriggers.Update(projectTrigger)
	assert.NoError(t, err)
	assert.NotNil(t, projectTrigger)

	return projectTrigger
}

func TestProjectTriggerAddGetUpdateDelete(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	space := GetDefaultSpace(t, client)
	require.NotNil(t, space)

	lifecycle := CreateTestLifecycle(t, client)
	require.NotNil(t, lifecycle)
	defer DeleteTestLifecycle(t, client, lifecycle)

	projectGroup := CreateTestProjectGroup(t, client)
	require.NotNil(t, projectGroup)
	defer DeleteTestProjectGroup(t, client, projectGroup)

	project := CreateTestProject(t, client, space, lifecycle, projectGroup)
	require.NotNil(t, project)
	defer DeleteTestProject(t, client, project)

	environment := CreateTestEnvironment(t, client)
	require.NotNil(t, environment)
	defer DeleteTestEnvironment(t, client, environment)

	projectTrigger := CreateTestProjectTrigger(t, client, project, environment)
	require.NotNil(t, lifecycle)
	defer DeleteTestProjectTrigger(t, client, projectTrigger)

	projectTrigger.Name = GetRandomName()
	updatedProjectTrigger := UpdateTestProjectTrigger(t, client, projectTrigger)
	require.NotNil(t, updatedProjectTrigger)
}

func TestProjectTriggerGetAll(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	space := GetDefaultSpace(t, client)
	require.NotNil(t, space)

	lifecycle := CreateTestLifecycle(t, client)
	require.NotNil(t, lifecycle)
	defer DeleteTestLifecycle(t, client, lifecycle)

	projectGroup := CreateTestProjectGroup(t, client)
	require.NotNil(t, projectGroup)
	defer DeleteTestProjectGroup(t, client, projectGroup)

	project := CreateTestProject(t, client, space, lifecycle, projectGroup)
	require.NotNil(t, project)
	defer DeleteTestProject(t, client, project)

	projectTriggers, err := client.ProjectTriggers.GetAll()
	require.NoError(t, err)
	require.NotNil(t, projectTriggers)
}

// ----- new -----

func New_CreateTestProjectTrigger(t *testing.T, client *client.Client, project *projects.Project) *triggers.ProjectTrigger {
	require.NotNil(t, project)

	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	space := GetDefaultSpace(t, client)
	require.NotNil(t, space)

	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, time.UTC)

	action := actions.NewAutoDeployAction(createRandomBoolean())
	filter := filters.NewOnceDailyScheduledTriggerFilter([]filters.Weekday{filters.Tuesday}, start)

	projectTrigger := triggers.NewProjectTrigger(internal.GetRandomName(), internal.GetRandomName(), createRandomBoolean(), project, action, filter)
	require.NotNil(t, projectTrigger)
	require.NoError(t, projectTrigger.Validate())

	createdProjectTrigger, err := client.ProjectTriggers.Add(projectTrigger)
	require.NoError(t, err)
	require.NotNil(t, createdProjectTrigger)
	require.NotEmpty(t, createdProjectTrigger.GetID())

	// verify the add operation was successful
	projectTriggerToCompare, err := triggers.GetById(client, space.ID, createdProjectTrigger.GetID())
	require.NoError(t, err)
	require.NotNil(t, projectTriggerToCompare)
	AssertEqualProjectTriggers(t, createdProjectTrigger, projectTriggerToCompare)

	return createdProjectTrigger
}

func New_DeleteTestProjectTrigger(t *testing.T, client *client.Client, projectTrigger *triggers.ProjectTrigger) {
	require.NotNil(t, projectTrigger)

	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	space := GetDefaultSpace(t, client)
	require.NotNil(t, space)

	err := triggers.DeleteById(client, space.ID, projectTrigger.ID)
	assert.NoError(t, err)

	// verify the delete operation was successful
	deletedProjectTrigger, err := triggers.GetById(client, space.ID, projectTrigger.GetID())
	assert.Error(t, err)
	assert.Nil(t, deletedProjectTrigger)
}

func New_UpdateTestProjectTrigger(t *testing.T, client *client.Client, projectTrigger *triggers.ProjectTrigger) *triggers.ProjectTrigger {
	require.NotNil(t, projectTrigger)

	if client == nil {
		client = getOctopusClient()
	}
	require.NotNil(t, client)

	space := GetDefaultSpace(t, client)
	require.NotNil(t, space)

	projectTrigger, err := triggers.Update(client, projectTrigger)
	assert.NoError(t, err)
	assert.NotNil(t, projectTrigger)

	return projectTrigger
}

func New_TestProjectTriggerAddGetUpdateDelete(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	space := GetDefaultSpace(t, client)
	require.NotNil(t, space)

	lifecycle := CreateTestLifecycle(t, client)
	require.NotNil(t, lifecycle)
	defer DeleteTestLifecycle(t, client, lifecycle)

	projectGroup := CreateTestProjectGroup(t, client)
	require.NotNil(t, projectGroup)
	defer DeleteTestProjectGroup(t, client, projectGroup)

	project := CreateTestProject(t, client, space, lifecycle, projectGroup)
	require.NotNil(t, project)
	defer DeleteTestProject(t, client, project)

	environment := CreateTestEnvironment(t, client)
	require.NotNil(t, environment)
	defer DeleteTestEnvironment(t, client, environment)

	projectTrigger := New_CreateTestProjectTrigger(t, client, project)
	require.NotNil(t, lifecycle)
	defer New_DeleteTestProjectTrigger(t, client, projectTrigger)

	projectTrigger.Name = GetRandomName()
	updatedProjectTrigger := New_UpdateTestProjectTrigger(t, client, projectTrigger)
	require.NotNil(t, updatedProjectTrigger)
}

func New_TestProjectTriggerGetAll(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	space := GetDefaultSpace(t, client)
	require.NotNil(t, space)

	lifecycle := CreateTestLifecycle(t, client)
	require.NotNil(t, lifecycle)
	defer DeleteTestLifecycle(t, client, lifecycle)

	projectGroup := CreateTestProjectGroup(t, client)
	require.NotNil(t, projectGroup)
	defer DeleteTestProjectGroup(t, client, projectGroup)

	project := CreateTestProject(t, client, space, lifecycle, projectGroup)
	require.NotNil(t, project)
	defer DeleteTestProject(t, client, project)

	projectTriggers, err := triggers.GetAll(client, space.ID)
	require.NoError(t, err)
	require.NotNil(t, projectTriggers)
}

func TestProjectTriggerDeployLatestReleaseToEnvironment(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	space := GetDefaultSpace(t, client)
	require.NotNil(t, space)

	environment := CreateTestEnvironment(t, client)
	require.NotNil(t, environment)
	defer DeleteTestEnvironment(t, client, environment)

	// the destination environment must be in the first phase of the project lifecycle
	phase := lifecycles.NewPhase(GetRandomName())
	phase.OptionalDeploymentTargets = []string{environment.GetID()}
	lifecycle := lifecycles.NewLifecycle(GetRandomName())
	lifecycle.Phases = []*lifecycles.Phase{phase}
	lifecycle, err := client.Lifecycles.Add(lifecycle)
	require.NoError(t, err)
	defer DeleteTestLifecycle(t, client, lifecycle)

	projectGroup := CreateTestProjectGroup(t, client)
	require.NotNil(t, projectGroup)
	defer DeleteTestProjectGroup(t, client, projectGroup)

	project := CreateTestProject(t, client, space, lifecycle, projectGroup)
	require.NotNil(t, project)
	defer DeleteTestProject(t, client, project)

	start := time.Date(2026, 1, 6, 9, 0, 0, 0, time.UTC)
	action := actions.NewDeployLatestReleaseToEnvironmentAction(environment.GetID(), false, "")
	filter := filters.NewOnceDailyScheduledTriggerFilter([]filters.Weekday{filters.Tuesday}, start)
	projectTrigger := triggers.NewProjectTrigger(GetRandomName(), "", true, project, action, filter)

	createdProjectTrigger, err := triggers.Add(client, projectTrigger)
	require.NoError(t, err)
	defer New_DeleteTestProjectTrigger(t, client, createdProjectTrigger)

	readProjectTrigger, err := triggers.GetById(client, space.ID, createdProjectTrigger.GetID())
	require.NoError(t, err)
	readAction, ok := readProjectTrigger.Action.(*actions.DeployLatestReleaseToEnvironmentAction)
	require.True(t, ok, "expected a DeployLatestReleaseToEnvironmentAction, got %T", readProjectTrigger.Action)
	assert.Equal(t, actions.DeployLatestReleaseToEnvironment, readAction.GetActionType())
	assert.Equal(t, environment.GetID(), readAction.Environment)
	assert.False(t, readAction.ShouldRedeploy)

	readAction.ShouldRedeploy = true
	updatedProjectTrigger, err := triggers.Update(client, readProjectTrigger)
	require.NoError(t, err)
	updatedAction, ok := updatedProjectTrigger.Action.(*actions.DeployLatestReleaseToEnvironmentAction)
	require.True(t, ok)
	assert.True(t, updatedAction.ShouldRedeploy)

	// the trigger is also read when listing the project's triggers
	projectTriggers, err := newclient.Get[resources.Resources[*triggers.ProjectTrigger]](client.HttpSession(), "/api/"+space.ID+"/projects/"+project.GetID()+"/triggers")
	require.NoError(t, err)
	require.Len(t, projectTriggers.Items, 1)
	assert.IsType(t, &actions.DeployLatestReleaseToEnvironmentAction{}, projectTriggers.Items[0].Action)
}

func TestProjectTriggerClearDescription(t *testing.T) {
	client := getOctopusClient()
	require.NotNil(t, client)

	space := GetDefaultSpace(t, client)
	require.NotNil(t, space)

	lifecycle := CreateTestLifecycle(t, client)
	require.NotNil(t, lifecycle)
	defer DeleteTestLifecycle(t, client, lifecycle)

	projectGroup := CreateTestProjectGroup(t, client)
	require.NotNil(t, projectGroup)
	defer DeleteTestProjectGroup(t, client, projectGroup)

	project := CreateTestProject(t, client, space, lifecycle, projectGroup)
	require.NotNil(t, project)
	defer DeleteTestProject(t, client, project)

	action := actions.NewAutoDeployAction(false)
	filter := filters.NewDeploymentTargetFilter([]string{}, []string{}, []string{"MachineAvailableForDeployment"}, []string{})
	projectTrigger := triggers.NewProjectTrigger(GetRandomName(), "", false, project, action, filter)

	createdProjectTrigger, err := triggers.Add(client, projectTrigger)
	require.NoError(t, err)
	defer New_DeleteTestProjectTrigger(t, client, createdProjectTrigger)
	assert.Empty(t, createdProjectTrigger.Description)

	createdProjectTrigger.Description = "a description to clear"
	_, err = triggers.Update(client, createdProjectTrigger)
	require.NoError(t, err)

	readProjectTrigger, err := triggers.GetById(client, space.ID, createdProjectTrigger.GetID())
	require.NoError(t, err)
	assert.Equal(t, "a description to clear", readProjectTrigger.Description)

	readProjectTrigger.Description = ""
	_, err = triggers.Update(client, readProjectTrigger)
	require.NoError(t, err)

	clearedProjectTrigger, err := triggers.GetById(client, space.ID, createdProjectTrigger.GetID())
	require.NoError(t, err)
	assert.Empty(t, clearedProjectTrigger.Description)
}
