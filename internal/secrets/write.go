package secrets

import (
	"github.com/zalando/go-keyring"
	"go.mattglei.ch/timber"
)

func (s Secrets) WriteToKeychain() {
	secrets := map[string]string{
		user_token_key: s.UserToken,
		app_token_key:  s.AppToken,
	}

	for key, value := range secrets {
		err := keyring.Set(keyring_service_name, key, value)
		if err != nil {
			timber.Fatal(err, "failed to set keyring value for", key)
		}
	}
}
