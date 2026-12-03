package filters

import "github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/packages"

// ArcFeedTriggerFilter is the filter of the placeholder trigger the server
// returns for a project that creates releases automatically from the built-in
// feed. The server builds it when triggers are read; it cannot be created or
// modified through the API.
type ArcFeedTriggerFilter struct {
	Packages []packages.DeploymentActionPackage `json:"Packages,omitempty"`

	triggerFilter
}

func NewArcFeedTriggerFilter(packages []packages.DeploymentActionPackage) *ArcFeedTriggerFilter {
	return &ArcFeedTriggerFilter{
		Packages:      packages,
		triggerFilter: *newTriggerFilter(ArcFeedFilter),
	}
}

func (t *ArcFeedTriggerFilter) GetFilterType() FilterType {
	return t.Type
}

func (t *ArcFeedTriggerFilter) SetFilterType(filterType FilterType) {
	t.Type = filterType
}

var _ ITriggerFilter = &ArcFeedTriggerFilter{}
