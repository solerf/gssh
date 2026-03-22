package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/solerf/gssh/local"
	"github.com/solerf/gssh/scan"
	"github.com/solerf/gssh/ssh"
)

type Setup struct {
	Algorithm string `short:"a" name:"algorithm" help:"Algorithm used to sign the key" default:"ed25519"`
}

func (s *Setup) Run(paths *local.Paths) error {
	configs, err := ssh.LoadConfig(paths.SshConfig)
	if err != nil {
		if !errors.Is(err, ssh.ErrSshConfigNotFound) {
			return fmt.Errorf("setup: %w", err)
		}
		fmt.Println("ssh config not found, new one will be created")
	}

	inHost := scan.NewInputNonEmpty("host")
	inHostName := scan.NewInputNonEmpty("hostname")
	inUser := scan.NewInputNonEmpty("user")

	if err = scan.StdIn(inHost, inHostName, inUser); err != nil {
		return fmt.Errorf("setup: %w", err)
	}

	if len(configs) > 0 && configs.ContainsHost(inHost.Answer) {
		return fmt.Errorf("host [%s] already exists in config [%s]", inHost.Answer, paths.SshConfig)
	}

	fmt.Println("preparing ssh-keygen")
	idPath, err := ssh.KeyGen(s.Algorithm, paths.SshDir)
	if err != nil {
		return err
	}

	config := ssh.NewConfig(inHost.Answer)
	config.Add("HostName", inHostName.Answer)
	config.Add("User", inUser.Answer)
	config.Add("AddKeysToAgent", "yes")
	config.Add("IdentityFile", strings.ReplaceAll(idPath, paths.HomeDir, ""))

	if err = ssh.Write(paths.SshConfig, config); err != nil {
		return fmt.Errorf("setup: %w", err)
	}

	fmt.Println("setup ok")
	return nil
}
