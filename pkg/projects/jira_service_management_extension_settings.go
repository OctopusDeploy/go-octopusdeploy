package projects

import (
	"encoding/json"

	ext "github.com/OctopusDeploy/go-octopusdeploy/v2/internal/extensions"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/extensions"
)

const (
	jsmChangeControlledKey       = "JsmChangeControlled"
	jsmConnectionIDKey           = "JsmConnectionId"
	jsmRunbookIDsKey             = "JsmRunbookIds"
	jsmServiceDeskProjectNameKey = "ServiceDeskProjectName"
)

type JiraServiceManagementExtensionSettings struct {
	// RunbookIDs are the runbooks in this project that require an approved change request.
	RunbookIDs []string

	ServiceDeskProjectName string

	ext.ConnectedChangeControlExtensionSettings

	// otherValues holds values this client doesn't model, so that a read followed
	// by an update doesn't remove settings that only the server knows about.
	otherValues map[string]interface{}
}

// NewJiraServiceManagementExtensionSettings creates an instance of extension settings for Jira Service Management (JSM).
func NewJiraServiceManagementExtensionSettings(connectionID string, isChangeControlled bool, serviceDeskProjectName string) *JiraServiceManagementExtensionSettings {
	return &JiraServiceManagementExtensionSettings{
		ServiceDeskProjectName:                  serviceDeskProjectName,
		ConnectedChangeControlExtensionSettings: ext.NewConnectedChangeControlExtensionSettings(extensions.JiraServiceManagementExtensionID, isChangeControlled, connectionID),
	}
}

func (j *JiraServiceManagementExtensionSettings) ConnectionID() string {
	return j.ConnectedChangeControlExtensionSettings.ConnectionID
}

func (j *JiraServiceManagementExtensionSettings) ExtensionID() extensions.ExtensionID {
	return j.ExtensionSettings.ExtensionID
}

func (j *JiraServiceManagementExtensionSettings) IsChangeControlled() bool {
	return j.ChangeControlExtensionSettings.IsChangeControlled
}

func (j *JiraServiceManagementExtensionSettings) SetConnectionID(connectionID string) {
	j.ConnectedChangeControlExtensionSettings.ConnectionID = connectionID
}

func (j *JiraServiceManagementExtensionSettings) SetExtensionID(extensionID extensions.ExtensionID) {
	j.ExtensionSettings.ExtensionID = extensionID
}

func (j *JiraServiceManagementExtensionSettings) SetIsChangeControlled(isChangeControlled bool) {
	j.ChangeControlExtensionSettings.IsChangeControlled = isChangeControlled
}

// MarshalJSON returns the Jira Service Management (JSM) extension settings as its JSON encoding.
//
// The server replaces all of a project's extension settings on update, so values
// read from the server that this client doesn't model are written back unchanged.
func (j JiraServiceManagementExtensionSettings) MarshalJSON() ([]byte, error) {
	values := make(map[string]interface{}, len(j.otherValues)+4)
	for k, v := range j.otherValues {
		values[k] = v
	}

	runbookIDs := j.RunbookIDs
	if runbookIDs == nil {
		runbookIDs = []string{}
	}

	values[jsmChangeControlledKey] = j.IsChangeControlled()
	values[jsmConnectionIDKey] = j.ConnectionID()
	values[jsmRunbookIDsKey] = runbookIDs
	values[jsmServiceDeskProjectNameKey] = j.ServiceDeskProjectName

	extensionSettings := struct {
		ExtensionID extensions.ExtensionID `json:"ExtensionId"`
		Values      map[string]interface{} `json:"Values"`
	}{
		ExtensionID: j.ExtensionID(),
		Values:      values,
	}

	return json.Marshal(extensionSettings)
}

// UnmarshalJSON sets the Jira Service Management (JSM) extension settings to its representation in JSON.
//
// The server stores these values verbatim, so any of them can come back as null;
// a project that isn't change controlled skips validation entirely and can be left
// with a null ServiceDeskProjectName. Values of an unexpected type are ignored
// rather than asserted, which would panic.
func (j *JiraServiceManagementExtensionSettings) UnmarshalJSON(b []byte) error {
	var fields struct {
		ExtensionID extensions.ExtensionID `json:"ExtensionId"`
		Values      map[string]interface{} `json:"Values"`
	}

	if err := json.Unmarshal(b, &fields); err != nil {
		return err
	}

	j.SetExtensionID(fields.ExtensionID)
	j.otherValues = nil

	for k, v := range fields.Values {
		switch k {
		case jsmChangeControlledKey:
			if value, ok := v.(bool); ok {
				j.SetIsChangeControlled(value)
			}
		case jsmConnectionIDKey:
			if value, ok := v.(string); ok {
				j.SetConnectionID(value)
			}
		case jsmRunbookIDsKey:
			if values, ok := v.([]interface{}); ok {
				j.RunbookIDs = make([]string, 0, len(values))
				for _, item := range values {
					if id, ok := item.(string); ok {
						j.RunbookIDs = append(j.RunbookIDs, id)
					}
				}
			}
		case jsmServiceDeskProjectNameKey:
			if value, ok := v.(string); ok {
				j.ServiceDeskProjectName = value
			}
		default:
			if j.otherValues == nil {
				j.otherValues = map[string]interface{}{}
			}
			j.otherValues[k] = v
		}
	}

	return nil
}

var (
	_ extensions.ExtensionSettings                       = &JiraServiceManagementExtensionSettings{}
	_ extensions.ChangeControlExtensionSettings          = &JiraServiceManagementExtensionSettings{}
	_ extensions.ConnectedChangeControlExtensionSettings = &JiraServiceManagementExtensionSettings{}
)
