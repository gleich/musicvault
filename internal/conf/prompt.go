package conf

import "go.mattglei.ch/musicvault/internal/prompt"

func Prompt() Config {
	return Config{
		Folder: prompt.Input("What folder should musicvault backup to?", false),
	}
}
