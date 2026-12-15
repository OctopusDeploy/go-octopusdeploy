package projects

import (
	"encoding/json"

	ext "github.com/OctopusDeploy/go-octopusdeploy/v2/internal/extensions"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/extensions"
)

// ServiceNowStateTransitionTarget is the state that a change request is moved to
// after a deployment completes.
type ServiceNowStateTransitionTarget string

const (
	ServiceNowStateTransitionTargetNone   = ServiceNowStateTransitionTarget("None")
	ServiceNowStateTransitionTargetReview = ServiceNowStateTransitionTarget("Review")
	ServiceNowStateTransitionTargetClosed = ServiceNowStateTransitionTarget("Closed")
)

const (
	serviceNowAutomaticStateTransitionKey       = "AutomaticStateTransition"
	serviceNowAutomaticStateTransitionTargetKey = "AutomaticStateTransitionTarget"
	serviceNowChangeControlledKey               = "ServiceNowChangeControlled"
	serviceNowConnectionIDKey                   = "ServiceNowConnectionId"
	serviceNowRunbookIDsKey                     = "ServiceNowRunbookIds"
	serviceNowStandardChangeTemplateNameKey     = "StandardChangeTemplateName"
)

type ServiceNowExtensionSettings struct {
	// Deprecated: the server ignores this value and derives it from AutomaticStateTransitionTarget.
	// Use AutomaticStateTransitionTarget instead.
	IsStateAutomaticallyTransitioned bool

	// AutomaticStateTransitionTarget is the state a standard change is moved to after a deployment.
	// An empty value is sent as ServiceNowStateTransitionTargetNone.
	AutomaticStateTransitionTarget ServiceNowStateTransitionTarget

	// RunbookIDs are the runbooks in this project that require an approved change request.
	RunbookIDs []string

	StandardChangeTemplateName string

	ext.ConnectedChangeControlExtensionSettings

	// otherValues holds values this client doesn't model, so that a read followed
	// by an update doesn't remove settings that only the server knows about.
	otherValues map[string]interface{}
}

// NewServiceNowExtensionSettings creates an instance of extension settings for ServiceNow.
func NewServiceNowExtensionSettings(connectionID string, isChangeControlled bool, standardChangeTemplateName string, isStateAutomaticallyTransitioned bool) *ServiceNowExtensionSettings {
	return &ServiceNowExtensionSettings{
		IsStateAutomaticallyTransitioned:        isStateAutomaticallyTransitioned,
		StandardChangeTemplateName:              standardChangeTemplateName,
		ConnectedChangeControlExtensionSettings: ext.NewConnectedChangeControlExtensionSettings(extensions.ServiceNowExtensionID, isChangeControlled, connectionID),
	}
}

func (s *ServiceNowExtensionSettings) ConnectionID() string {
	return s.ConnectedChangeControlExtensionSettings.ConnectionID
}

func (s *ServiceNowExtensionSettings) ExtensionID() extensions.ExtensionID {
	return s.ExtensionSettings.ExtensionID
}

func (s *ServiceNowExtensionSettings) IsChangeControlled() bool {
	return s.ChangeControlExtensionSettings.IsChangeControlled
}

func (s *ServiceNowExtensionSettings) SetConnectionID(connectionID string) {
	s.ConnectedChangeControlExtensionSettings.ConnectionID = connectionID
}

func (s *ServiceNowExtensionSettings) SetExtensionID(extensionID extensions.ExtensionID) {
	s.ExtensionSettings.ExtensionID = extensionID
}

func (s *ServiceNowExtensionSettings) SetIsChangeControlled(isChangeControlled bool) {
	s.ChangeControlExtensionSettings.IsChangeControlled = isChangeControlled
}

// MarshalJSON returns the ServiceNow extension settings as its JSON encoding.
//
// Every value is always written, including an empty StandardChangeTemplateName.
// The server treats empty as "no standard change template", and the portal reads
// the key back without guarding against it being absent.
//
// The server replaces all of a project's extension settings on update, so values
// read from the server that this client doesn't model are written back unchanged.
func (s ServiceNowExtensionSettings) MarshalJSON() ([]byte, error) {
	values := make(map[string]interface{}, len(s.otherValues)+6)
	for k, v := range s.otherValues {
		values[k] = v
	}

	target := s.AutomaticStateTransitionTarget
	if target == "" {
		target = ServiceNowStateTransitionTargetNone
	}

	runbookIDs := s.RunbookIDs
	if runbookIDs == nil {
		runbookIDs = []string{}
	}

	values[serviceNowAutomaticStateTransitionKey] = s.IsStateAutomaticallyTransitioned
	values[serviceNowAutomaticStateTransitionTargetKey] = target
	values[serviceNowRunbookIDsKey] = runbookIDs
	values[serviceNowStandardChangeTemplateNameKey] = s.StandardChangeTemplateName
	values[serviceNowChangeControlledKey] = s.IsChangeControlled()
	values[serviceNowConnectionIDKey] = s.ConnectionID()

	extensionSettings := struct {
		ExtensionID extensions.ExtensionID `json:"ExtensionId"`
		Values      map[string]interface{} `json:"Values"`
	}{
		ExtensionID: s.ExtensionID(),
		Values:      values,
	}

	return json.Marshal(extensionSettings)
}

// UnmarshalJSON sets the ServiceNow extension settings to its representation in JSON.
//
// The server stores these values verbatim, so any of them can come back as null;
// StandardChangeTemplateName in particular is optional and is null on projects that
// don't use a standard change template. Values of an unexpected type are ignored
// rather than asserted, which would panic.
func (s *ServiceNowExtensionSettings) UnmarshalJSON(b []byte) error {
	var fields struct {
		ExtensionID extensions.ExtensionID `json:"ExtensionId"`
		Values      map[string]interface{} `json:"Values"`
	}

	if err := json.Unmarshal(b, &fields); err != nil {
		return err
	}

	s.SetExtensionID(fields.ExtensionID)
	s.otherValues = nil

	for k, v := range fields.Values {
		switch k {
		case serviceNowAutomaticStateTransitionKey:
			if value, ok := v.(bool); ok {
				s.IsStateAutomaticallyTransitioned = value
			}
		case serviceNowAutomaticStateTransitionTargetKey:
			if value, ok := v.(string); ok {
				s.AutomaticStateTransitionTarget = ServiceNowStateTransitionTarget(value)
			}
		case serviceNowRunbookIDsKey:
			if values, ok := v.([]interface{}); ok {
				s.RunbookIDs = make([]string, 0, len(values))
				for _, item := range values {
					if id, ok := item.(string); ok {
						s.RunbookIDs = append(s.RunbookIDs, id)
					}
				}
			}
		case serviceNowStandardChangeTemplateNameKey:
			if value, ok := v.(string); ok {
				s.StandardChangeTemplateName = value
			}
		case serviceNowChangeControlledKey:
			if value, ok := v.(bool); ok {
				s.SetIsChangeControlled(value)
			}
		case serviceNowConnectionIDKey:
			if value, ok := v.(string); ok {
				s.SetConnectionID(value)
			}
		default:
			if s.otherValues == nil {
				s.otherValues = map[string]interface{}{}
			}
			s.otherValues[k] = v
		}
	}

	if s.AutomaticStateTransitionTarget == "" {
		s.AutomaticStateTransitionTarget = ServiceNowStateTransitionTargetNone
	}

	return nil
}

var (
	_ extensions.ExtensionSettings                       = &ServiceNowExtensionSettings{}
	_ extensions.ChangeControlExtensionSettings          = &ServiceNowExtensionSettings{}
	_ extensions.ConnectedChangeControlExtensionSettings = &ServiceNowExtensionSettings{}
)
