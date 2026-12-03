package e2e

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/client"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/configuration"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubpolicies"
)

const retiringTemplatesAndPoliciesToggle = "retiring-templates-and-policies"

func isFeatureToggleEnabled(t *testing.T, octopusClient *client.Client, name string) bool {
	t.Helper()

	toggles, err := configuration.Get(octopusClient, &configuration.FeatureToggleConfigurationQuery{Name: name})
	require.NoError(t, err)
	for _, toggle := range toggles.FeatureToggles {
		if toggle.Name == name {
			return toggle.IsEnabled
		}
	}
	return false
}

func newPolicyDraft(gitRef string) platformhubpolicies.PolicyDraft {
	slug := "e2e_" + strings.ReplaceAll(uuid.New().String(), "-", "")[:12]
	return platformhubpolicies.PolicyDraft{
		GitRef:          gitRef,
		Slug:            slug,
		Name:            "e2e " + slug,
		ScopeRego:       fmt.Sprintf("package %s\n\ndefault evaluate := true\n", slug),
		ConditionsRego:  fmt.Sprintf("package %s\n\ndefault result := {\"allowed\": true}\n", slug),
		ViolationAction: "warn",
	}
}

type publishedPolicyKey struct{ slug, version string }

func (k publishedPolicyKey) GetSlug() string    { return k.slug }
func (k publishedPolicyKey) GetVersion() string { return k.version }

type policyKey struct{ gitRef, slug string }

func (k policyKey) GetGitRef() string { return k.gitRef }
func (k policyKey) GetSlug() string   { return k.slug }

func TestPlatformHubPolicyDelete(t *testing.T) {
	octopusClient := getOctopusClient()
	require.NotNil(t, octopusClient)
	gitRef := requirePlatformHubGit(t, octopusClient)

	draft := newPolicyDraft(gitRef)
	_, err := platformhubpolicies.Add(octopusClient, draft, "Create e2e policy")
	require.NoError(t, err)

	if !isFeatureToggleEnabled(t, octopusClient, retiringTemplatesAndPoliciesToggle) {
		// The route is only served with the toggle on, so the policy is left in Git.
		err := platformhubpolicies.Delete(octopusClient, gitRef, draft.Slug, platformhubpolicies.DeleteOptions{})
		require.Error(t, err)
		assert.True(t, isNotFound(err), "expected a not found error without the feature toggle: %v", err)
		t.Skipf("the %s feature toggle is off, so the server can't delete policies", retiringTemplatesAndPoliciesToggle)
	}

	_, err = platformhubpolicies.Publish(octopusClient, policyKey{gitRef: gitRef, slug: draft.Slug}, "1.0.0")
	require.NoError(t, err)
	version := publishedPolicyKey{slug: draft.Slug, version: "1.0.0"}
	_, err = platformhubpolicies.ActivateVersion(octopusClient, version)
	require.NoError(t, err)

	// The active version was published from this branch, so the server refuses.
	err = platformhubpolicies.Delete(octopusClient, gitRef, draft.Slug, platformhubpolicies.DeleteOptions{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Deactivate it before deleting the policy")

	_, err = platformhubpolicies.DeactivateVersion(octopusClient, version)
	require.NoError(t, err)

	require.NoError(t, platformhubpolicies.Delete(octopusClient, gitRef, draft.Slug, platformhubpolicies.DeleteOptions{ChangeDescription: "Delete e2e policy"}))

	_, err = platformhubpolicies.GetBySlug(octopusClient, gitRef, draft.Slug)
	assert.True(t, isNotFound(err), "expected the policy to be deleted: %v", err)

	versions, err := platformhubpolicies.ListVersions(octopusClient, platformhubpolicies.PublishedPoliciesQuery{Slug: draft.Slug})
	require.NoError(t, err)
	assert.Empty(t, versions.Items, "versions published from the branch are deleted with the policy")

	err = platformhubpolicies.Delete(octopusClient, gitRef, draft.Slug, platformhubpolicies.DeleteOptions{})
	assert.True(t, isNotFound(err), "expected deleting it again to be not found: %v", err)
}
