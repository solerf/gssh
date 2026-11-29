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
	inHost := scan.NewInputNonEmpty("host (local alias for the host)")
	inHostName := scan.NewInputNonEmpty("hostname (direction of the host)")
	inUser := scan.NewInputNonEmpty("user (user to access)")

	if err := scan.StdIn(inHost, inHostName, inUser); err != nil {
		return fmt.Errorf("setup: %w", err)
	}

	config, err := getOrCreate(paths.SSHConfig)
	if err != nil {
		return err
	}

	if config.ContainsHost(inHost.Answer) {
		return fmt.Errorf("host [%s] already exists in config [%s]", inHost.Answer, paths.SSHConfig)
	}

	fmt.Println("preparing ssh-keygen")
	idPath, err := ssh.KeyGen(s.Algorithm, paths.SSHDir)
	if err != nil {
		return err
	}

	section := ssh.NewSection()
	section.Add("Host", inHost.Answer)
	section.Add("HostName", inHostName.Answer)
	section.Add("User", inUser.Answer)
	section.Add("IdentityFile", strings.ReplaceAll(idPath, paths.HomeDir, ""))

	config.Sections = append(config.Sections, section)
	if err = ssh.Write(paths.SSHConfig, config); err != nil {
		return fmt.Errorf("setup: %w", err)
	}

	fmt.Println("setup ok")
	return nil
}

func getOrCreate(sshConfigPath string) (*ssh.Config, error) {
	config, err := ssh.LoadConfig(sshConfigPath)
	if err != nil {
		if !errors.Is(err, ssh.ErrSSHConfigNotFound) {
			return nil, fmt.Errorf("setup: %w", err)
		}
		fmt.Println("ssh config not found, new one will be created")
		return ssh.NewConfigWithDefaults(), nil
	}
	return config, nil
}
