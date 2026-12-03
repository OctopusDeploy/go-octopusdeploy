package e2e

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprojecttemplates"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/projects"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/templatedprojects"
)

// isNotFound reports whether a request failed because the server doesn't have
// the route, which older servers return for routes added later.
func isNotFound(err error) bool {
	var apiError *core.APIError
	if errors.As(err, &apiError) {
		return apiError.StatusCode == http.StatusNotFound
	}
	return false
}

// TestTemplatedProjectService authors a project template with a deployment
// process, a channel, a lifecycle, parameters and variables, publishes and
// shares it, creates a project from it and sets the project's parameter
// values. It needs the project-template-lifecycles,
// project-templates-managed-lifecycles-and-channels and
// retiring-templates-and-policies feature toggles.
func TestTemplatedProjectService(t *testing.T) {
	octopusClient := getOctopusClient()
	require.NotNil(t, octopusClient)
	gitRef := requirePlatformHubGit(t, octopusClient)
	spaceID := getFirstSpaceID(t, octopusClient)

	name := internal.GetRandomName()
	template, err := platformhubprojecttemplates.Add(octopusClient, platformhubprojecttemplates.ProjectTemplateDraft{GitRef: gitRef, Name: name}, "Create e2e project template")
	require.NoError(t, err)
	slug := template.Slug
	defer cleanUpProjectTemplate(t, octopusClient, gitRef, slug)

	if _, err := platformhubprojecttemplates.ListChannels(octopusClient, platformhubprojecttemplates.ChannelsQuery{GitRef: gitRef, TemplateSlug: slug}); err != nil && strings.Contains(err.Error(), "feature toggle is not enabled") {
		t.Skipf("the server doesn't serve project template channels and lifecycles: %v", err)
	}
	require.Equal(t, []string{platformhubprojecttemplates.ManagedTemplateResourceChannelsAndLifecycles}, template.ManagedTemplateResources)

	// Parameters
	parameterSet, err := platformhubprojecttemplates.UpdateParameterSet(octopusClient, gitRef, &platformhubprojecttemplates.ParameterSet{
		ProjectTemplateSlug: slug,
		Parameters: []*platformhubprojecttemplates.Parameter{
			{
				Name:            "Greeting",
				Label:           "Greeting",
				HelpText:        "What to say",
				DisplaySettings: map[string]string{"Octopus.ControlType": "SingleLineText"},
				Values:          []*platformhubprojecttemplates.ParameterValue{{Value: "hello"}},
			},
			{Name: "Environments", Label: "Environments", DisplaySettings: map[string]string{"Octopus.ControlType": "Environments"}},
			{Name: "Pool", Label: "Worker pool", DisplaySettings: map[string]string{"Octopus.ControlType": "WorkerPool"}},
		},
	}, "Set e2e parameters")
	require.NoError(t, err)
	require.Len(t, parameterSet.Parameters, 3)
	assert.Equal(t, "What to say", parameterSet.Parameters[0].HelpText)
	assert.Equal(t, "hello", parameterSet.Parameters[0].Values[0].Value)

	// The server echoes a parameter without values as null, but reads it back with an empty list.
	readParameterSet, err := platformhubprojecttemplates.GetParameterSet(octopusClient, gitRef, slug)
	require.NoError(t, err)
	require.Len(t, readParameterSet.Parameters, 3)
	assert.Equal(t, parameterSet.Parameters[0], readParameterSet.Parameters[0])
	assert.Nil(t, parameterSet.Parameters[1].Values)
	assert.Equal(t, []*platformhubprojecttemplates.ParameterValue{}, readParameterSet.Parameters[1].Values)

	// Deployment process
	process, err := platformhubprojecttemplates.UpdateDeploymentProcess(octopusClient, &platformhubprojecttemplates.DeploymentProcess{
		ProjectTemplateSlug: slug,
		GitRef:              gitRef,
		Steps: []*platformhubprojecttemplates.ProcessElement{
			platformhubprojecttemplates.NewStepElement(newScriptStep("Say hello", "echo #{Greeting}")),
			platformhubprojecttemplates.NewSlotElement("App steps", "app-steps", "Steps the project adds"),
		},
	}, "Set e2e deployment process")
	require.NoError(t, err)
	require.Len(t, process.Steps, 2)
	assert.Equal(t, platformhubprojecttemplates.ProcessElementTypeStep, process.Steps[0].Type)
	assert.Equal(t, "say-hello", process.Steps[0].Slug)
	require.Len(t, process.Steps[0].Actions, 1)
	assert.Equal(t, "Pool", process.Steps[0].Actions[0].WorkerPoolVariable)
	assert.True(t, process.Steps[1].IsSlot())
	assert.Equal(t, "app-steps", process.Steps[1].Slug)
	assert.Equal(t, "Steps the project adds", process.Steps[1].Description)

	readProcess, err := platformhubprojecttemplates.GetDeploymentProcess(octopusClient, gitRef, slug)
	require.NoError(t, err)
	require.Len(t, readProcess.Steps, 2)
	assert.Equal(t, "Say hello", readProcess.Steps[0].Name)
	assert.True(t, readProcess.Steps[1].IsSlot())

	// The resolved process leaves out slots.
	resolvedProcess, err := platformhubprojecttemplates.GetResolvedDeploymentProcess(octopusClient, gitRef, slug)
	require.NoError(t, err)
	require.Len(t, resolvedProcess.Steps, 1)
	assert.Equal(t, "Say hello", resolvedProcess.Steps[0].Name)

	// Lifecycles
	lifecycle, err := platformhubprojecttemplates.AddLifecycle(octopusClient, &platformhubprojecttemplates.Lifecycle{
		ProjectTemplateSlug: slug,
		GitRef:              gitRef,
		Name:                "Fast track",
		Phases:              []*platformhubprojecttemplates.Phase{{Name: "Everywhere", ManualEnvironments: []string{"Environments"}}},
	}, "Add e2e lifecycle")
	require.NoError(t, err)
	assert.Equal(t, "fast-track", lifecycle.Slug)
	require.Len(t, lifecycle.Phases, 1)
	assert.Equal(t, []string{"Environments"}, lifecycle.Phases[0].ManualEnvironments)
	assert.Empty(t, lifecycle.Phases[0].AutomaticEnvironments)
	require.NotNil(t, lifecycle.ReleaseRetentionPolicy)
	assert.True(t, lifecycle.ReleaseRetentionPolicy.ShouldKeepForever)

	lifecycle.Description = "Straight to any environment"
	lifecycle, err = platformhubprojecttemplates.UpdateLifecycle(octopusClient, lifecycle, "Change e2e lifecycle")
	require.NoError(t, err)
	assert.Equal(t, "Straight to any environment", lifecycle.Description)

	readLifecycle, err := platformhubprojecttemplates.GetLifecycle(octopusClient, gitRef, slug, "fast-track")
	require.NoError(t, err)
	assert.Equal(t, lifecycle, readLifecycle)

	lifecycles, err := platformhubprojecttemplates.ListLifecycles(octopusClient, platformhubprojecttemplates.LifecyclesQuery{GitRef: gitRef, TemplateSlug: slug})
	require.NoError(t, err)
	assert.Equal(t, 2, lifecycles.TotalResults)

	// The default lifecycle has no phases, so its preview has a phase for the environments parameter.
	previews, err := platformhubprojecttemplates.ListLifecyclePreviews(octopusClient, platformhubprojecttemplates.LifecyclesQuery{GitRef: gitRef, TemplateSlug: slug, PartialName: "Default"})
	require.NoError(t, err)
	require.Len(t, previews.Items, 1)
	require.Len(t, previews.Items[0].Phases, 1)
	assert.Equal(t, []string{"Environments"}, previews.Items[0].Phases[0].ManualEnvironments)

	temporaryLifecycle, err := platformhubprojecttemplates.AddLifecycle(octopusClient, &platformhubprojecttemplates.Lifecycle{ProjectTemplateSlug: slug, GitRef: gitRef, Name: "Temporary"}, "")
	require.NoError(t, err)
	require.NoError(t, platformhubprojecttemplates.DeleteLifecycle(octopusClient, gitRef, slug, temporaryLifecycle.Slug, "Delete e2e lifecycle"))
	_, err = platformhubprojecttemplates.GetLifecycle(octopusClient, gitRef, slug, temporaryLifecycle.Slug)
	assert.Error(t, err)

	// Channels
	channel, err := platformhubprojecttemplates.AddChannel(octopusClient, &platformhubprojecttemplates.Channel{
		ProjectTemplateSlug: slug,
		GitRef:              gitRef,
		Name:                "Hotfix",
		Lifecycle:           "fast-track",
	}, "Add e2e channel")
	require.NoError(t, err)
	assert.Equal(t, "hotfix", channel.Slug)
	assert.Equal(t, "fast-track", channel.Lifecycle)
	assert.False(t, channel.IsDefault)

	channel.Description = "Urgent fixes"
	channel, err = platformhubprojecttemplates.UpdateChannel(octopusClient, channel, "Change e2e channel")
	require.NoError(t, err)
	assert.Equal(t, "Urgent fixes", channel.Description)

	readChannel, err := platformhubprojecttemplates.GetChannel(octopusClient, gitRef, slug, "hotfix")
	require.NoError(t, err)
	assert.Equal(t, channel, readChannel)

	channelList, err := platformhubprojecttemplates.ListChannels(octopusClient, platformhubprojecttemplates.ChannelsQuery{GitRef: gitRef, TemplateSlug: slug})
	require.NoError(t, err)
	assert.Equal(t, 2, channelList.TotalResults)

	temporaryChannel, err := platformhubprojecttemplates.AddChannel(octopusClient, &platformhubprojecttemplates.Channel{ProjectTemplateSlug: slug, GitRef: gitRef, Name: "Temporary"}, "")
	require.NoError(t, err)
	require.NoError(t, platformhubprojecttemplates.DeleteChannel(octopusClient, gitRef, slug, temporaryChannel.Slug, "Delete e2e channel"))
	_, err = platformhubprojecttemplates.GetChannel(octopusClient, gitRef, slug, temporaryChannel.Slug)
	assert.Error(t, err)

	// Variables
	variableSet, err := platformhubprojecttemplates.UpdateVariableSet(octopusClient, gitRef, &platformhubprojecttemplates.VariableSet{
		ProjectTemplateSlug: slug,
		Variables: []*platformhubprojecttemplates.Variable{
			{Name: "Colour", Value: "blue", Description: "The colour", Scope: map[string][]string{platformhubprojecttemplates.ScopeFieldEnvironmentParameter: {"Environments"}}},
		},
	}, "Set e2e variables")
	require.NoError(t, err)
	require.Len(t, variableSet.Variables, 1)
	assert.Equal(t, "String", variableSet.Variables[0].Type)

	readVariableSet, err := platformhubprojecttemplates.GetVariableSet(octopusClient, gitRef, slug)
	require.NoError(t, err)
	require.Len(t, readVariableSet.Variables, 1)
	assert.Equal(t, "Colour", readVariableSet.Variables[0].Name)
	assert.Equal(t, "blue", readVariableSet.Variables[0].Value)
	assert.Equal(t, map[string][]string{platformhubprojecttemplates.ScopeFieldEnvironmentParameter: {"Environments"}}, readVariableSet.Variables[0].Scope)

	sensitiveVariableSet, err := platformhubprojecttemplates.GetSensitiveVariableSet(octopusClient, slug)
	require.NoError(t, err)
	assert.Empty(t, sensitiveVariableSet.Variables)

	sensitiveVariableSet.Variables = []*platformhubprojecttemplates.Variable{{Name: "Password", Value: "secret", Type: platformhubprojecttemplates.VariableTypeSensitive}}
	sensitiveVariableSet, err = platformhubprojecttemplates.UpdateSensitiveVariableSet(octopusClient, sensitiveVariableSet)
	require.NoError(t, err)
	require.Len(t, sensitiveVariableSet.Variables, 1)
	assert.Empty(t, sensitiveVariableSet.Variables[0].Value)

	// A second update must send the version the server returned.
	sensitiveVariableSet.Variables[0].Value = "new secret"
	staleVariableSet := *sensitiveVariableSet
	staleVariableSet.Version++
	_, err = platformhubprojecttemplates.UpdateSensitiveVariableSet(octopusClient, &staleVariableSet)
	assert.Error(t, err)
	updatedSensitiveVariableSet, err := platformhubprojecttemplates.UpdateSensitiveVariableSet(octopusClient, sensitiveVariableSet)
	require.NoError(t, err)
	assert.Equal(t, sensitiveVariableSet.Version+1, updatedSensitiveVariableSet.Version)
	assert.Equal(t, sensitiveVariableSet.Variables[0].ID, updatedSensitiveVariableSet.Variables[0].ID)

	// The server only links to HTTPS repositories of Git providers it knows.
	_, err = platformhubprojecttemplates.GetLink(octopusClient, gitRef, slug)
	require.NoError(t, err)

	// Publish and share
	version, err := platformhubprojecttemplates.CreateVersion(octopusClient, platformhubprojecttemplates.VersionDraft{GitRef: gitRef, Slug: slug, Version: "1.0.0"})
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", version.Version)

	refs, err := platformhubprojecttemplates.ListPublishedRefs(octopusClient, slug)
	if isNotFound(err) {
		t.Logf("the server doesn't have the published refs route: %v", err)
	} else {
		require.NoError(t, err)
		assert.Contains(t, refs, &platformhubprojecttemplates.PublishedRef{Name: gitRef, CanonicalName: "refs/heads/" + gitRef})
	}

	_, err = platformhubprojecttemplates.ShareWithSpaces(octopusClient, platformhubprojecttemplates.Share{GitRef: gitRef, Slug: slug, IndividuallySharedSpaceIDs: []string{spaceID}})
	require.NoError(t, err)

	available, err := templatedprojects.ListAvailableProjectTemplates(octopusClient, templatedprojects.AvailableProjectTemplatesQuery{SpaceID: spaceID, PartialName: name})
	require.NoError(t, err)
	require.Len(t, available.ProjectTemplates, 1)
	assert.Equal(t, slug, available.ProjectTemplates[0].Slug)
	require.NotNil(t, available.ProjectTemplates[0].LatestVersion)
	assert.Equal(t, "1.0.0", available.ProjectTemplates[0].LatestVersion.Version)

	versionSummary, err := templatedprojects.GetVersionSummary(octopusClient, spaceID, slug)
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", versionSummary.LatestStableVersion)
	assert.False(t, versionSummary.IsOnlyPreRelease)

	// Create a project from the template. It gets its lifecycle from the template.
	projectGroup := CreateTestProjectGroup(t, octopusClient)
	defer DeleteTestProjectGroup(t, octopusClient, projectGroup)

	newProject := projects.NewProject(internal.GetRandomName(), "", projectGroup.GetID())
	newProject.SpaceID = spaceID
	newProject.ProjectTemplateDetails = &projects.ProjectTemplateDetails{Slug: slug, VersionMask: "1.x"}
	project, err := projects.Add(octopusClient, newProject)
	require.NoError(t, err)
	projectDeleted := false
	defer func() {
		if !projectDeleted {
			assert.NoError(t, projects.DeleteByID(octopusClient, spaceID, project.GetID()))
		}
	}()

	require.NotNil(t, project.ProjectTemplateDetails)
	assert.Equal(t, slug, project.ProjectTemplateDetails.Slug)
	assert.Equal(t, "1.x", project.ProjectTemplateDetails.VersionMask)
	assert.True(t, project.ProjectTemplateDetails.IsShared)
	assert.True(t, project.ProjectTemplateDetails.ManagedChannelsAndLifecycles)
	assert.Equal(t, template.Lifecycle, project.LifecycleID)

	summary, err := templatedprojects.GetSummary(octopusClient, spaceID, project.GetID())
	require.NoError(t, err)
	assert.Equal(t, slug, summary.Slug)
	assert.Equal(t, name, summary.Name)
	assert.Equal(t, "1.0.0", summary.Version)

	parameters, err := templatedprojects.GetParameters(octopusClient, spaceID, project.GetID())
	require.NoError(t, err)
	require.Len(t, parameters.Parameters, 3)
	assert.Empty(t, parameters.ParameterValues)

	// Set the project's parameter values
	environment := CreateTestEnvironment(t, octopusClient)
	defer DeleteTestEnvironment(t, octopusClient, environment)

	workerPools, err := octopusClient.WorkerPools.GetAll()
	require.NoError(t, err)
	require.NotEmpty(t, workerPools)

	values, err := templatedprojects.UpdateParameterValues(octopusClient, spaceID, project.GetID(), []*templatedprojects.ParameterValue{
		templatedprojects.NewParameterValue("Greeting", "hi there"),
		templatedprojects.NewParameterValue("Environments", environment.GetID()),
		templatedprojects.NewParameterValue("Pool", workerPools[0].ID),
	})
	require.NoError(t, err)
	assert.Len(t, values, 3)

	parameters, err = templatedprojects.GetParameters(octopusClient, spaceID, project.GetID())
	require.NoError(t, err)
	require.Len(t, parameters.ParameterValues, 3)
	parameterValues := map[string]string{}
	for _, value := range parameters.ParameterValues {
		require.NotNil(t, value.Value)
		parameterValues[value.Name] = value.Value.Value
	}
	assert.Equal(t, map[string]string{"Greeting": "hi there", "Environments": environment.GetID(), "Pool": workerPools[0].ID}, parameterValues)

	status, err := templatedprojects.GetValuesStatus(octopusClient, spaceID, project.GetID())
	if isNotFound(err) {
		t.Logf("the server doesn't have the values status route: %v", err)
	} else {
		require.NoError(t, err)
		assert.True(t, status.HasValidTemplateValues)
	}

	// Updating the project keeps it on the template.
	project.Description = "Created from a project template"
	project, err = projects.Update(octopusClient, project)
	require.NoError(t, err)
	assert.Equal(t, "Created from a project template", project.Description)
	require.NotNil(t, project.ProjectTemplateDetails)
	assert.Equal(t, slug, project.ProjectTemplateDetails.Slug)

	// Delete the project, then unshare and delete the template.
	require.NoError(t, projects.DeleteByID(octopusClient, spaceID, project.GetID()))
	projectDeleted = true

	_, err = platformhubprojecttemplates.ShareWithSpaces(octopusClient, platformhubprojecttemplates.Share{GitRef: gitRef, Slug: slug})
	require.NoError(t, err)
	require.NoError(t, platformhubprojecttemplates.Delete(octopusClient, gitRef, slug, platformhubprojecttemplates.DeleteOptions{ChangeDescription: "Delete e2e project template", DeleteAllVersions: true}))

	_, err = platformhubprojecttemplates.GetBySlug(octopusClient, gitRef, slug)
	assert.Error(t, err)
	versions, err := platformhubprojecttemplates.ListVersions(octopusClient, platformhubprojecttemplates.VersionsQuery{Slug: slug})
	require.NoError(t, err)
	assert.Empty(t, versions)
}
