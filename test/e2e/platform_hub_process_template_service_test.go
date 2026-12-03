package e2e

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/client"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/deployments"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprocesstemplates"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubversioncontrolsettings"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/spaces"
)

// requirePlatformHubGit returns the default branch of the Platform Hub Git
// repository, skipping the test when the server can't read the repository.
func requirePlatformHubGit(t *testing.T, octopusClient *client.Client) string {
	t.Helper()

	settings, err := platformhubversioncontrolsettings.Get(octopusClient)
	if err != nil || settings.DefaultBranch == "" {
		t.Skipf("Platform Hub version control isn't configured: %v", err)
	}

	if _, err := platformhubprocesstemplates.List(octopusClient, platformhubprocesstemplates.ProcessTemplatesQuery{GitRef: settings.DefaultBranch, Take: 1}); err != nil {
		t.Skipf("Platform Hub Git repository can't be read: %v", err)
	}

	return settings.DefaultBranch
}

// getFirstSpaceID returns the ID of a space to share templates with.
func getFirstSpaceID(t *testing.T, octopusClient *client.Client) string {
	t.Helper()

	result, err := octopusClient.Spaces.Get(spaces.SpacesQuery{Take: 1})
	require.NoError(t, err)
	require.NotEmpty(t, result.Items)

	return result.Items[0].GetID()
}

func newScriptStep(name string, script string) *platformhubprocesstemplates.Step {
	action := deployments.NewDeploymentAction(name, "Octopus.Script")
	action.WorkerPoolVariable = "Pool"
	action.Properties["Octopus.Action.Script.ScriptSource"] = core.NewPropertyValue("Inline", false)
	action.Properties["Octopus.Action.Script.Syntax"] = core.NewPropertyValue("Bash", false)
	action.Properties["Octopus.Action.Script.ScriptBody"] = core.NewPropertyValue(script, false)
	action.Properties["Octopus.Action.RunOnServer"] = core.NewPropertyValue("true", false)

	step := platformhubprocesstemplates.NewStep(name)
	step.Actions = []*deployments.DeploymentAction{action}
	return step
}

func newTemplateParameters() []*platformhubprocesstemplates.Parameter {
	return []*platformhubprocesstemplates.Parameter{
		{
			Name:            "Greeting",
			Label:           "Greeting",
			HelpText:        "What to say",
			DisplaySettings: map[string]string{"Octopus.ControlType": "SingleLineText"},
			Values: []*platformhubprocesstemplates.ParameterValue{
				{Value: core.NewPropertyValue("hello", false)},
			},
		},
		{
			Name:            "Pool",
			Label:           "Worker pool",
			DisplaySettings: map[string]string{"Octopus.ControlType": "WorkerPool"},
		},
	}
}

// cleanUpProcessTemplate unshares and deletes a process template that a test
// left behind. The server refuses to unshare a template once its Git file is
// gone, so this unshares first.
func cleanUpProcessTemplate(t *testing.T, octopusClient *client.Client, gitRef string, slug string) {
	if _, err := platformhubprocesstemplates.GetBySlug(octopusClient, gitRef, slug); err != nil {
		return
	}

	_, err := platformhubprocesstemplates.ShareWithSpaces(octopusClient, platformhubprocesstemplates.Share{GitRef: gitRef, Slug: slug})
	assert.NoError(t, err)
	assert.NoError(t, platformhubprocesstemplates.Delete(octopusClient, gitRef, slug, platformhubprocesstemplates.DeleteOptions{ChangeDescription: "Delete e2e process template"}))
}

func TestPlatformHubProcessTemplateService(t *testing.T) {
	octopusClient := getOctopusClient()
	require.NotNil(t, octopusClient)
	gitRef := requirePlatformHubGit(t, octopusClient)
	spaceID := getFirstSpaceID(t, octopusClient)

	name := internal.GetRandomName()
	created, err := platformhubprocesstemplates.Add(octopusClient, platformhubprocesstemplates.ProcessTemplateDraft{
		GitRef:      gitRef,
		Name:        name,
		Description: "Created by an e2e test",
	}, "Create e2e process template")
	require.NoError(t, err)
	require.NotEmpty(t, created.Slug)
	defer cleanUpProcessTemplate(t, octopusClient, gitRef, created.Slug)

	assert.Equal(t, name, created.Name)
	assert.Equal(t, "refs/heads/"+gitRef, created.GitRef)
	assert.Equal(t, "refs/heads/"+gitRef+"|"+created.Slug, created.ID)
	assert.Equal(t, "Created by an e2e test", created.Description)
	assert.Empty(t, created.Steps)
	assert.Empty(t, created.Parameters)

	read, err := platformhubprocesstemplates.GetBySlug(octopusClient, gitRef, created.Slug)
	require.NoError(t, err)
	assert.Equal(t, created, read)

	listed, err := platformhubprocesstemplates.List(octopusClient, platformhubprocesstemplates.ProcessTemplatesQuery{GitRef: gitRef})
	require.NoError(t, err)
	var found bool
	for _, processTemplate := range listed.ProcessTemplates {
		found = found || processTemplate.Slug == created.Slug
	}
	assert.True(t, found, "the new process template is listed")

	// Add steps, parameters and an icon.
	read.Description = "Updated by an e2e test"
	read.Icon = &platformhubprocesstemplates.Icon{ID: "rocket", Color: "#3CA4F3"}
	read.Steps = []*platformhubprocesstemplates.Step{newScriptStep("Say hello", "echo #{Greeting}")}
	read.Parameters = newTemplateParameters()
	updated, err := platformhubprocesstemplates.Update(octopusClient, read, "Update e2e process template")
	require.NoError(t, err)

	assert.Equal(t, "Updated by an e2e test", updated.Description)
	assert.Equal(t, &platformhubprocesstemplates.Icon{ID: "rocket", Color: "#3CA4F3"}, updated.Icon)
	require.Len(t, updated.Steps, 1)
	step := updated.Steps[0]
	assert.Equal(t, "say-hello", step.Slug)
	assert.NotEmpty(t, step.GetID())
	require.Len(t, step.Actions, 1)
	assert.Equal(t, "Pool", step.Actions[0].WorkerPoolVariable)
	assert.Equal(t, "echo #{Greeting}", step.Actions[0].Properties["Octopus.Action.Script.ScriptBody"].Value)
	require.Len(t, updated.Parameters, 2)
	assert.Equal(t, "What to say", updated.Parameters[0].HelpText)
	require.Len(t, updated.Parameters[0].Values, 1)
	assert.Equal(t, "hello", updated.Parameters[0].Values[0].Value.Value)
	assert.Empty(t, updated.Parameters[1].Values)

	// Sending back what was read keeps the steps, their IDs and slugs.
	unchanged, err := platformhubprocesstemplates.Update(octopusClient, updated, "")
	require.NoError(t, err)
	assert.Equal(t, updated.Steps[0].GetID(), unchanged.Steps[0].GetID())
	assert.Equal(t, updated.Steps[0].Actions[0].GetID(), unchanged.Steps[0].Actions[0].GetID())
	assert.Equal(t, "say-hello", unchanged.Steps[0].Actions[0].Slug)

	// An empty description and a nil icon clear them.
	unchanged.Description = ""
	unchanged.Icon = nil
	cleared, err := platformhubprocesstemplates.Update(octopusClient, unchanged, "")
	require.NoError(t, err)
	assert.Empty(t, cleared.Description)
	assert.Nil(t, cleared.Icon)

	// Versions
	_, err = platformhubprocesstemplates.CreateVersion(octopusClient, platformhubprocesstemplates.VersionDraft{GitRef: gitRef, Slug: created.Slug, Version: "not-a-version"})
	assert.Error(t, err)

	version, err := platformhubprocesstemplates.CreateVersion(octopusClient, platformhubprocesstemplates.VersionDraft{GitRef: gitRef, Slug: created.Slug, Version: "1.0.0"})
	require.NoError(t, err)
	assert.NotEmpty(t, version.ID)
	assert.Equal(t, created.Slug, version.Slug)
	assert.Equal(t, "1.0.0", version.Version)
	assert.Equal(t, "refs/heads/"+gitRef, version.GitRef)
	assert.NotEmpty(t, version.GitCommit)
	assert.False(t, version.IsPreRelease)
	assert.False(t, version.PublishedDate.IsZero())
	require.Len(t, version.Steps, 1)
	require.Len(t, version.Parameters, 2)

	preRelease, err := platformhubprocesstemplates.CreateVersion(octopusClient, platformhubprocesstemplates.VersionDraft{GitRef: gitRef, Slug: created.Slug, Version: "1.1.0-beta.1", IsPreRelease: true})
	require.NoError(t, err)
	assert.True(t, preRelease.IsPreRelease)

	versions, err := platformhubprocesstemplates.ListVersions(octopusClient, platformhubprocesstemplates.VersionsQuery{Slug: created.Slug})
	require.NoError(t, err)
	assert.Len(t, versions, 2)

	page, err := platformhubprocesstemplates.ListVersions(octopusClient, platformhubprocesstemplates.VersionsQuery{Slug: created.Slug, Take: 1})
	require.NoError(t, err)
	assert.Len(t, page, 1)

	published, err := platformhubprocesstemplates.GetPublishedVersion(octopusClient, created.Slug, "1.0.X")
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", published.ProcessTemplateVersion)
	require.NotNil(t, published.ProcessTemplate)
	assert.Equal(t, created.Slug, published.ProcessTemplate.Slug)
	assert.Equal(t, version.GitCommit, published.ProcessTemplate.GitRef)
	require.Len(t, published.ProcessTemplate.Steps, 1)

	// Sharing
	sharing, err := platformhubprocesstemplates.GetSharingConfiguration(octopusClient, created.Slug)
	require.NoError(t, err)
	assert.Empty(t, sharing.IndividuallySharedSpaceIDs)
	assert.False(t, sharing.SharedToAllSpaces)

	shared, err := platformhubprocesstemplates.ShareWithSpaces(octopusClient, platformhubprocesstemplates.Share{GitRef: gitRef, Slug: created.Slug, IndividuallySharedSpaceIDs: []string{spaceID}})
	require.NoError(t, err)
	assert.Equal(t, []string{spaceID}, shared.IndividuallySharedSpaceIDs)

	sharing, err = platformhubprocesstemplates.GetSharingConfiguration(octopusClient, created.Slug)
	require.NoError(t, err)
	assert.Equal(t, []string{spaceID}, sharing.IndividuallySharedSpaceIDs)

	sharedToAll, err := platformhubprocesstemplates.ShareWithSpaces(octopusClient, platformhubprocesstemplates.Share{GitRef: gitRef, Slug: created.Slug, ShareToAllSpaces: true})
	require.NoError(t, err)
	assert.True(t, sharedToAll.SharedToAllSpaces)

	unshared, err := platformhubprocesstemplates.ShareWithSpaces(octopusClient, platformhubprocesstemplates.Share{GitRef: gitRef, Slug: created.Slug})
	require.NoError(t, err)
	assert.False(t, unshared.SharedToAllSpaces)
	assert.Empty(t, unshared.IndividuallySharedSpaceIDs)

	_, err = platformhubprocesstemplates.ShareWithSpaces(octopusClient, platformhubprocesstemplates.Share{GitRef: gitRef, Slug: created.Slug, IndividuallySharedSpaceIDs: []string{"Spaces-999999"}})
	assert.Error(t, err)

	// Delete
	require.NoError(t, platformhubprocesstemplates.Delete(octopusClient, gitRef, created.Slug, platformhubprocesstemplates.DeleteOptions{ChangeDescription: "Delete e2e process template"}))
	deleted, err := platformhubprocesstemplates.GetBySlug(octopusClient, gitRef, created.Slug)
	assert.Error(t, err)
	assert.Nil(t, deleted)
}
