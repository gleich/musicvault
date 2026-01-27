package secrets

import "go.mattglei.ch/musicvault/internal/prompt"

func Prompt() Secrets {
	return Secrets{
		AppToken:  prompt.Input("Apple Music APP Token", true),
		UserToken: prompt.Input("Apple Music USER Token", true),
	}
}
