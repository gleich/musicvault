package main

import (
	"time"

	"go.mattglei.ch/musicvault/internal/cli"
	"go.mattglei.ch/timber"
)

func main() {
	timber.Timezone(time.Local)
	timber.TimeFormat("03:04:05")
	cli.Execute()
}
