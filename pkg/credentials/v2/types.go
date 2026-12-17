package v2

// Type is the type of a Git credential in the v2 API.
type Type string

const (
	TypeSshKey           = Type("SshKey")
	TypeUsernamePassword = Type("UsernamePassword")
)
