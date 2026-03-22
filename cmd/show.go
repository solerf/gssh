package cmd

import (
	"fmt"

	"github.com/solerf/gssh/local"
	"github.com/solerf/gssh/ssh"
)

type Show struct {
	Host string `arg:"" default:"" help:"Show specific host, if not provided all hosts are show"`
}

func (s *Show) Run(paths *local.Paths) error {
	if len(s.Host) == 0 {
		all, err := ssh.LoadConfig(paths.SshConfig)
		if err != nil {
			return err
		}

		fmt.Print(all)
		return nil
	}

	config, err := ssh.FindConfig(paths.SshConfig, s.Host)
	if err != nil {
		return err
	}

	fmt.Print(config)
	return nil
}
