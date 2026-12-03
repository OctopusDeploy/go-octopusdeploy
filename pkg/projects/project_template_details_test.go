package projects_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/projects"
)

func TestProjectTemplateDetailsMarshalJSON(t *testing.T) {
	project := projects.NewProject("Shop", "", "ProjectGroups-1")
	project.ProjectTemplateDetails = &projects.ProjectTemplateDetails{Slug: "web-service", VersionMask: "1.x"}

	data, err := json.Marshal(project)
	require.NoError(t, err)

	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &fields))
	assert.JSONEq(t, `{"Slug":"web-service","VersionMask":"1.x"}`, string(fields["ProjectTemplateDetails"]))
}

func TestProjectWithoutTemplateOmitsProjectTemplateDetails(t *testing.T) {
	data, err := json.Marshal(projects.NewProject("Shop", "Lifecycles-1", "ProjectGroups-1"))
	require.NoError(t, err)

	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &fields))
	assert.NotContains(t, fields, "ProjectTemplateDetails")
}

func TestProjectTemplateDetailsUnmarshalJSON(t *testing.T) {
	var project projects.Project
	err := json.Unmarshal([]byte(`{
	  "Id": "Projects-1",
	  "Name": "Shop",
	  "LifecycleId": "default",
	  "ProjectGroupId": "ProjectGroups-1",
	  "ProjectTemplateDetails": {
	    "Slug": "web-service",
	    "VersionMask": "1.x",
	    "IsShared": true,
	    "ManagedChannelsAndLifecycles": true
	  }
	}`), &project)
	require.NoError(t, err)

	assert.Equal(t, &projects.ProjectTemplateDetails{
		Slug:                         "web-service",
		VersionMask:                  "1.x",
		IsShared:                     true,
		ManagedChannelsAndLifecycles: true,
	}, project.ProjectTemplateDetails)
}
