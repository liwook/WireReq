package secrets

const (
	// AuthTokenField is the account suffix for a bearer token.
	AuthTokenField = "token"
	// AuthPasswordField is the account suffix for a basic-auth password.
	AuthPasswordField = "password"
	// AuthAPIKeyField is the account suffix for an API key value.
	AuthAPIKeyField = "api-key"
)

// AuthKey names the secret that belongs to one authentication field of a
// request.
func AuthKey(requestID, field string) string {
	return "auth/" + requestID + "/" + field
}

// EnvironmentKey names the secret that belongs to one variable of an
// environment.
func EnvironmentKey(environmentID, variableID string) string {
	return "env/" + environmentID + "/" + variableID
}
