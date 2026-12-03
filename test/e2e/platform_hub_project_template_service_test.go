package e2e

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/internal"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/client"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprocesstemplates"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprojecttemplates"
)

// cleanUpProjectTemplate unshares and deletes a project template that a test
// left behind. Servers
// without the retiring-templates-and-policies feature toggle can't delete
// project templates, so the template is left in Git and logged.
func cleanUpProjectTemplate(t *testing.T, octopusClient *client.Client, gitRef string, slug string) {
	if _, err := platformhubprojecttemplates.GetBySlug(octopusClient, gitRef, slug); err != nil {
		return
	}

	_, err := platformhubprojecttemplates.ShareWithSpaces(octopusClient, platformhubprojecttemplates.Share{GitRef: gitRef, Slug: slug})
	assert.NoError(t, err)

	err = platformhubprojecttemplates.Delete(octopusClient, gitRef, slug, platformhubprojecttemplates.DeleteOptions{ChangeDescription: "Delete e2e project template"})
	if err != nil && strings.Contains(err.Error(), "feature toggle is not enabled") {
		t.Logf("the server can't delete project templates, so %q is left on %q: %v", slug, gitRef, err)
		return
	}
	assert.NoError(t, err)
}

func TestPlatformHubProjectTemplateService(t *testing.T) {
	octopusClient := getOctopusClient()
	require.NotNil(t, octopusClient)
	gitRef := requirePlatformHubGit(t, octopusClient)
	spaceID := getFirstSpaceID(t, octopusClient)

	name := internal.GetRandomName()
	created, err := platformhubprojecttemplates.Add(octopusClient, platformhubprojecttemplates.ProjectTemplateDraft{
		GitRef:      gitRef,
		Name:        name,
		Description: "Created by an e2e test",
		Icon:        &platformhubprocesstemplates.Icon{ID: "globe", Color: "#3CA4F3"},
	}, "Create e2e project template")
	require.NoError(t, err)
	require.NotEmpty(t, created.Slug)
	defer cleanUpProjectTemplate(t, octopusClient, gitRef, created.Slug)

	assert.Equal(t, name, created.Name)
	assert.Equal(t, "refs/heads/"+gitRef, created.GitRef)
	assert.Equal(t, "Created by an e2e test", created.Description)
	assert.Equal(t, &platformhubprocesstemplates.Icon{ID: "globe", Color: "#3CA4F3"}, created.Icon)
	assert.Equal(t, core.TenantedDeploymentMode("Untenanted"), created.TenantedDeploymentMode)
	assert.Equal(t, "Octopus", created.Persistence)
	assert.NotEmpty(t, created.Lifecycle)

	read, err := platformhubprojecttemplates.GetBySlug(octopusClient, gitRef, created.Slug)
	require.NoError(t, err)
	assert.Equal(t, created, read)

	listed, err := platformhubprojecttemplates.List(octopusClient, platformhubprojecttemplates.ProjectTemplatesQuery{GitRef: gitRef, PartialName: name})
	require.NoError(t, err)
	require.Len(t, listed.ProjectTemplates, 1)
	assert.Equal(t, created.Slug, listed.ProjectTemplates[0].Slug)
	assert.Empty(t, listed.ProjectTemplates[0].Version)

	read.Description = "Updated by an e2e test"
	read.TenantedDeploymentMode = core.TenantedDeploymentMode("TenantedOrUntenanted")
	updated, err := platformhubprojecttemplates.Update(octopusClient, read, "Update e2e project template")
	require.NoError(t, err)
	assert.Equal(t, "Updated by an e2e test", updated.Description)
	assert.Equal(t, core.TenantedDeploymentMode("TenantedOrUntenanted"), updated.TenantedDeploymentMode)
	assert.Equal(t, created.Icon, updated.Icon)
	assert.Equal(t, created.Lifecycle, updated.Lifecycle)

	// The server won't publish a project template without deployment steps.
	_, err = platformhubprojecttemplates.CreateVersion(octopusClient, platformhubprojecttemplates.VersionDraft{GitRef: gitRef, Slug: created.Slug, Version: "1.0.0"})
	assert.ErrorContains(t, err, "without deployment steps")

	versions, err := platformhubprojecttemplates.ListVersions(octopusClient, platformhubprojecttemplates.VersionsQuery{Slug: created.Slug})
	require.NoError(t, err)
	assert.Empty(t, versions)

	// Sharing
	sharing, err := platformhubprojecttemplates.GetSharingConfiguration(octopusClient, created.Slug)
	require.NoError(t, err)
	assert.Empty(t, sharing.IndividuallySharedSpaceIDs)
	assert.False(t, sharing.SharedToAllSpaces)

	shared, err := platformhubprojecttemplates.ShareWithSpaces(octopusClient, platformhubprojecttemplates.Share{GitRef: gitRef, Slug: created.Slug, IndividuallySharedSpaceIDs: []string{spaceID}})
	require.NoError(t, err)
	assert.Equal(t, []string{spaceID}, shared.IndividuallySharedSpaceIDs)

	sharing, err = platformhubprojecttemplates.GetSharingConfiguration(octopusClient, created.Slug)
	require.NoError(t, err)
	assert.Equal(t, []string{spaceID}, sharing.IndividuallySharedSpaceIDs)

	sharedToAll, err := platformhubprojecttemplates.ShareWithSpaces(octopusClient, platformhubprojecttemplates.Share{GitRef: gitRef, Slug: created.Slug, ShareToAllSpaces: true})
	require.NoError(t, err)
	assert.True(t, sharedToAll.SharedToAllSpaces)

	unshared, err := platformhubprojecttemplates.ShareWithSpaces(octopusClient, platformhubprojecttemplates.Share{GitRef: gitRef, Slug: created.Slug})
	require.NoError(t, err)
	assert.False(t, unshared.SharedToAllSpaces)
	assert.Empty(t, unshared.IndividuallySharedSpaceIDs)
}
