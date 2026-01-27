package prompt

import (
	"github.com/charmbracelet/huh"
	"go.mattglei.ch/timber"
)

func Input(title string, password bool) string {
	var s string

	var echoMode huh.EchoMode
	if password {
		echoMode = huh.EchoModePassword
	} else {
		echoMode = huh.EchoModeNormal
	}

	err := huh.NewInput().
		Title(title).
		EchoMode(echoMode).
		Value(&s).
		WithTheme(Theme).
		Run()
	if err != nil {
		timber.Fatalf(err, `failed to run input for "%s"`, title)
	}
	return s
}
