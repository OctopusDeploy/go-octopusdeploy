package projects

// ProjectTemplateDetails links a project to the Platform Hub project template
// it is created from. The template must have a published version that
// matches the version mask and be shared with the project's space.
type ProjectTemplateDetails struct {
	// Slug is the slug of the project template.
	Slug string `json:"Slug"`
	// VersionMask selects the published version the project uses, in the
	// form "1.x", "1.2.x" or "prerelease".
	VersionMask string `json:"VersionMask"`
	// IsShared is true while the template is shared with the project's
	// space. It is read only.
	IsShared bool `json:"IsShared,omitempty"`
	// ManagedChannelsAndLifecycles is true when the project gets its
	// channels and lifecycles from the template. It is read only.
	ManagedChannelsAndLifecycles bool `json:"ManagedChannelsAndLifecycles,omitempty"`
}
