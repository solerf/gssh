package main

import (
	"github.com/alecthomas/kong"
	"github.com/solerf/gssh/cmd"
	"github.com/solerf/gssh/local"
)

/*
Host github.com # the string the user gives as input on the CLI when invoking SSH (alias)
	HostName github.com # the string that the SSH client will output over the network when attempting to connect to the server (real host)
	User git
	AddKeysToAgent True
	IdentityFile ./ssh/xxx
*/

var gssh struct {
	Show  cmd.Show  `cmd:"" help:"Show details for all or specific configuration"`
	Key   cmd.Key   `cmd:"" help:"Generate new SSH Key under ~/.ssh"`
	Setup cmd.Setup `cmd:"" help:"Setup a new SSH Key & Config under ~/.ssh"`
}

func main() {
	kong.UsageOnError()
	ctx := kong.Parse(&gssh)

	run := func() error {
		paths, err := local.Get()
		if err != nil {
			return err
		}
		return ctx.Run(paths)
	}

	ctx.FatalIfErrorf(run())
}
