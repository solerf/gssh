package cmd

import (
	"github.com/solerf/gssh/local"
	"github.com/solerf/gssh/ssh"
)

type Key struct {
	Algorithm string `short:"a" name:"algorithm" help:"Algorithm used to sign the key" default:"ed25519"`
}

func (s *Key) Run(paths *local.Paths) error {
	if _, err := ssh.KeyGen(s.Algorithm, paths.SSHDir); err != nil {
		return err
	}
	return nil
}
