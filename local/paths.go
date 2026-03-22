package local

import (
	"fmt"
	"os"
	"path/filepath"
)

type Paths struct {
	HomeDir   string
	SshDir    string
	SshConfig string
}

func Get() (*Paths, error) {
	homeDir, err := getHomeDir()
	if err != nil {
		return nil, err
	}

	sshDir := filepath.Join(homeDir, ".ssh")
	_, err = os.Stat(sshDir)
	if err != nil {
		return nil, fmt.Errorf("get ssh dir: %w", err)
	}

	configFile := filepath.Join(sshDir, "config")
	_, err = os.Stat(configFile)
	if err != nil {
		return nil, fmt.Errorf("get ssh config: %w", err)
	}

	return &Paths{
		HomeDir:   homeDir,
		SshDir:    sshDir,
		SshConfig: configFile,
	}, nil
}

func getHomeDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get user home dir: %w", err)
	}
	return homeDir, nil
}
