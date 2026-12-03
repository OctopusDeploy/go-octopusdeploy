package actions

// DeployLatestReleaseToEnvironmentAction deploys the latest release of a
// project to an environment in the first phase of its lifecycle.
type DeployLatestReleaseToEnvironmentAction struct {
	Environment    string `json:"EnvironmentId"`
	ShouldRedeploy bool   `json:"ShouldRedeployWhenReleaseIsCurrent"`
	Variables      string `json:"Variables"`

	scopedDeploymentAction
}

func NewDeployLatestReleaseToEnvironmentAction(environment string, shouldRedeploy bool, variables string) *DeployLatestReleaseToEnvironmentAction {
	return &DeployLatestReleaseToEnvironmentAction{
		Environment:            environment,
		ShouldRedeploy:         shouldRedeploy,
		Variables:              variables,
		scopedDeploymentAction: *newScopedDeploymentAction(DeployLatestReleaseToEnvironment),
	}
}

func (a *DeployLatestReleaseToEnvironmentAction) GetActionType() ActionType {
	return a.Type
}

func (a *DeployLatestReleaseToEnvironmentAction) SetActionType(actionType ActionType) {
	a.Type = actionType
}

var _ ITriggerAction = &DeployLatestReleaseToEnvironmentAction{}
