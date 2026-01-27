package secrets

const (
	keyring_service_name = "musicvault"

	user_token_key = "user_token"
	app_token_key  = "app_token"
)

type Secrets struct {
	AppToken  string
	UserToken string
}
