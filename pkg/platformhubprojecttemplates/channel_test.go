package platformhubprojecttemplates

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/channels"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
)

// channelResponse is shaped like the server's ProjectTemplateChannelResource.
const channelResponse = `{
  "ProjectTemplateSlug": "web-service",
  "GitRef": "refs/heads/main",
  "Name": "Hotfix",
  "Slug": "hotfix",
  "Lifecycle": "fast-track",
  "IsDefault": false,
  "Rules": [{ "Id": "rule-1", "VersionRange": "[1.0,2.0)", "ActionPackages": [{ "DeploymentAction": "deploy", "PackageReference": "app" }] }],
  "GitReferenceRules": ["refs/heads/hotfix/*"],
  "GitResourceRules": [],
  "CustomFieldDefinitions": [{ "FieldName": "Ticket", "Description": "The ticket number" }],
  "Type": "Lifecycle",
  "Description": "Urgent fixes",
  "TenantTags": ["Region"]
}`

func TestListChannels(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{
	  "ItemType": "ProjectTemplateChannel",
	  "TotalResults": 3,
	  "ItemsPerPage": 1,
	  "NumberOfPages": 3,
	  "LastPageNumber": 2,
	  "Items": [`+channelResponse+`]
	}`)

	result, err := ListChannels(client, ChannelsQuery{GitRef: "refs/heads/main", TemplateSlug: "web-service", PartialName: "hot", Skip: 1, Take: 1})
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/projecttemplates/web-service/channels?partialName=hot&skip=1&take=1", requests[0].URI)
	assert.Equal(t, 3, result.TotalResults)
	require.Len(t, result.Items, 1)
	assert.Equal(t, "hotfix", result.Items[0].Slug)
}

func TestListChannelsInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := ListChannels(client, ChannelsQuery{TemplateSlug: "web-service"})
	assert.ErrorContains(t, err, "GitRef")

	_, err = ListChannels(client, ChannelsQuery{GitRef: "main"})
	assert.ErrorContains(t, err, "TemplateSlug")
}

func TestGetChannel(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, channelResponse)

	channel, err := GetChannel(client, "main", "web-service", "hotfix")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, "/api/platformhub/main/projecttemplates/web-service/channels/hotfix", requests[0].URI)

	assert.Equal(t, "web-service", channel.ProjectTemplateSlug)
	assert.Equal(t, "refs/heads/main", channel.GitRef)
	assert.Equal(t, "Hotfix", channel.Name)
	assert.Equal(t, "fast-track", channel.Lifecycle)
	assert.Equal(t, "Urgent fixes", channel.Description)
	assert.Equal(t, channels.ChannelTypeLifecycle, channel.Type)
	require.Len(t, channel.Rules, 1)
	assert.Equal(t, "[1.0,2.0)", channel.Rules[0].VersionRange)
	require.Len(t, channel.Rules[0].ActionPackages, 1)
	assert.Equal(t, "deploy", channel.Rules[0].ActionPackages[0].DeploymentAction)
	assert.Equal(t, []string{"refs/heads/hotfix/*"}, channel.GitReferenceRules)
	assert.Equal(t, []channels.ChannelCustomFieldDefinition{{FieldName: "Ticket", Description: "The ticket number"}}, channel.CustomFieldDefinitions)
	assert.Equal(t, []string{"Region"}, channel.TenantTags)
}

func TestGetChannelInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := GetChannel(client, "", "web-service", "hotfix")
	assert.ErrorContains(t, err, "gitRef")

	_, err = GetChannel(client, "main", "", "hotfix")
	assert.ErrorContains(t, err, "templateSlug")

	_, err = GetChannel(client, "main", "web-service", "")
	assert.ErrorContains(t, err, "channelSlug")
}

func TestAddChannel(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, channelResponse)

	created, err := AddChannel(client, &Channel{
		ProjectTemplateSlug: "web-service",
		GitRef:              "main",
		Name:                "Hotfix",
		Slug:                "ignored",
		Lifecycle:           "fast-track",
		Description:         "Urgent fixes",
		TenantTags:          []string{"Region"},
	}, "Add channel")
	require.NoError(t, err)
	assert.Equal(t, "hotfix", created.Slug)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPost, requests[0].Method)
	assert.Equal(t, "/api/platformhub/main/projecttemplates/web-service/channels", requests[0].URI)
	assert.JSONEq(t, `{
	  "GitRef": "main",
	  "TemplateSlug": "web-service",
	  "Name": "Hotfix",
	  "Lifecycle": "fast-track",
	  "Description": "Urgent fixes",
	  "IsDefault": false,
	  "Rules": [],
	  "GitReferenceRules": [],
	  "GitResourceRules": [],
	  "CustomFieldDefinitions": [],
	  "TenantTags": ["Region"],
	  "ChangeDescription": "Add channel"
	}`, requests[0].Body)
}

func TestAddChannelInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := AddChannel(client, nil, "")
	assert.ErrorContains(t, err, "channel")

	_, err = AddChannel(client, &Channel{ProjectTemplateSlug: "web-service", Name: "Hotfix"}, "")
	assert.ErrorContains(t, err, "GitRef")

	_, err = AddChannel(client, &Channel{GitRef: "main", Name: "Hotfix"}, "")
	assert.ErrorContains(t, err, "ProjectTemplateSlug")

	_, err = AddChannel(client, &Channel{GitRef: "main", ProjectTemplateSlug: "web-service"}, "")
	assert.ErrorContains(t, err, "Name")
}

func TestUpdateChannel(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, channelResponse)

	_, err := UpdateChannel(client, &Channel{
		ProjectTemplateSlug: "web-service",
		GitRef:              "refs/heads/main",
		Name:                "Hotfix",
		Slug:                "hotfix",
		IsDefault:           true,
		Type:                channels.ChannelTypeLifecycle,
		Rules:               []channels.ChannelRule{{VersionRange: "[1.0,2.0)"}},
	}, "Change channel")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodPut, requests[0].Method)
	assert.Equal(t, "/api/platformhub/refs%2Fheads%2Fmain/projecttemplates/web-service/channels/hotfix", requests[0].URI)
	assert.JSONEq(t, `{
	  "GitRef": "refs/heads/main",
	  "TemplateSlug": "web-service",
	  "ChannelSlug": "hotfix",
	  "Name": "Hotfix",
	  "IsDefault": true,
	  "Type": "Lifecycle",
	  "Rules": [{ "VersionRange": "[1.0,2.0)" }],
	  "GitReferenceRules": [],
	  "GitResourceRules": [],
	  "CustomFieldDefinitions": [],
	  "TenantTags": [],
	  "ChangeDescription": "Change channel"
	}`, requests[0].Body)
}

func TestUpdateChannelInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	_, err := UpdateChannel(client, &Channel{GitRef: "main", ProjectTemplateSlug: "web-service", Name: "Hotfix"}, "")
	assert.ErrorContains(t, err, "Slug")
}

func TestDeleteChannel(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{}`)

	err := DeleteChannel(client, "main", "web-service", "hotfix", "Remove channel")
	require.NoError(t, err)

	require.Len(t, requests, 1)
	assert.Equal(t, http.MethodDelete, requests[0].Method)
	assert.Equal(t, "/api/platformhub/main/projecttemplates/web-service/channels/hotfix?changeDescription=Remove%20channel", requests[0].URI)
}

func TestDeleteChannelWithoutCommitMessage(t *testing.T) {
	var requests []recordedRequest
	client := newTestClient(t, &requests, `{}`)

	require.NoError(t, DeleteChannel(client, "main", "web-service", "hotfix", ""))

	require.Len(t, requests, 1)
	assert.Equal(t, "/api/platformhub/main/projecttemplates/web-service/channels/hotfix", requests[0].URI)
}

func TestDeleteChannelInvalid(t *testing.T) {
	client := newclient.NewClient(&newclient.HttpSession{})

	assert.ErrorContains(t, DeleteChannel(client, "main", "web-service", "", ""), "channelSlug")
}
