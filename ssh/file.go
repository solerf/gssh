package ssh

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

var (
	ErrSshConfigOpen     = errors.New("open ssh config")
	ErrSshConfigRead     = errors.New("read ssh config")
	ErrSshConfigNotFound = errors.New("ssh config not found")
)

func LoadConfig(configFile string) (Configs, error) {
	cf, err := os.Open(configFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: %w", ErrSshConfigNotFound, err)
		}
		return nil, fmt.Errorf("%w: %w", ErrSshConfigOpen, err)
	}
	defer cf.Close()

	configs := make(Configs, 0, 5)
	configIdx := 0

	scanner := bufio.NewScanner(bufio.NewReader(cf))
	for scanner.Scan() {
		if scanner.Err() != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("%w: %w", ErrSshConfigRead, scanner.Err())
		}

		line := strings.TrimSpace(scanner.Text())
		if len(line) == 0 {
			continue
		}

		split := strings.Split(line, " ")
		key, value := strings.TrimSpace(split[0]), strings.TrimSpace(split[1])

		if key == hostKey {
			configs = append(configs, emptyConfig())
			if len(configs[configIdx].Host()) > 0 {
				configIdx++
			}
		}

		configs[configIdx].Add(key, value)
	}

	return configs, nil
}

func FindConfig(configFile string, configName string) (*Config, error) {
	configs, err := LoadConfig(configFile)
	if err != nil {
		return nil, err
	}

	idx := slices.IndexFunc(configs, func(c Config) bool {
		return c.Host() == configName
	})

	if idx == -1 {
		return nil, fmt.Errorf("%w [%s]", ErrSshConfigNotFound, configName)
	}
	return &configs[idx], nil
}

func Write(configFilepath string, config *Config) error {
	content := []byte("\n" + config.String())
	if _, err := os.Stat(configFilepath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if wErr := os.WriteFile(configFilepath, content, 0600); wErr != nil {
				return fmt.Errorf("write config file: %w", wErr)
			}
			return nil
		}
		return err
	}

	cf, err := os.OpenFile(configFilepath, os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrSshConfigOpen, err)
	}
	defer cf.Close()

	if _, err = cf.Write(content); err != nil {
		return fmt.Errorf("write config file: %w", err)
	}
	return nil
}
