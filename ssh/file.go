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
	ErrSSHConfigOpen     = errors.New("open ssh config")
	ErrSSHConfigRead     = errors.New("read ssh config")
	ErrSSHConfigNotFound = errors.New("ssh config not found")
)

func LoadConfig(configFile string) (*Config, error) {
	cf, err := os.Open(configFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: %w", ErrSSHConfigNotFound, err)
		}
		return nil, fmt.Errorf("%w: %w", ErrSSHConfigOpen, err)
	}
	defer cf.Close()

	sections := make([]ConfigSection, 0, 3)
	configIdx := 0

	scanner := bufio.NewScanner(bufio.NewReader(cf))
	for scanner.Scan() {
		if scanner.Err() != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("%w: %w", ErrSSHConfigRead, scanner.Err())
		}

		line := strings.TrimSpace(scanner.Text())
		if len(line) == 0 || strings.HasPrefix(line, "#") {
			continue
		}

		split := strings.Split(line, " ")
		key, value := strings.TrimSpace(split[0]), strings.TrimSpace(split[1])

		// it should also handle `Match`, but will not do it
		if key == hostKey || key == ignoreUnknown {
			// empty section
			sections = append(sections, ConfigSection{
				entries: make([]entry, 0, 3),
			})

			currentSection := sections[configIdx]
			if currentSection.Host() != "" || currentSection.isIgnore() {
				configIdx++
			}
		}

		sections[configIdx].Add(key, value)
	}

	return &Config{
		Sections: sections,
	}, nil
}

func FindConfig(configFile string, host string) (*ConfigSection, error) {
	config, err := LoadConfig(configFile)
	if err != nil {
		return nil, err
	}

	idx := slices.IndexFunc(config.Sections, func(c ConfigSection) bool {
		return c.Host() == host
	})

	if idx == -1 {
		return nil, fmt.Errorf("%w [%s]", ErrSSHConfigNotFound, host)
	}
	return &config.Sections[idx], nil
}

func Write(configFilepath string, config *Config) error {
	if _, err := os.Stat(configFilepath); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("stat config file at write: %w", err)
		}

		if err := os.WriteFile(configFilepath, []byte(config.String()), 0600); err != nil {
			return fmt.Errorf("write config file: %w", err)
		}
		return nil
	}

	content, err := os.ReadFile(configFilepath)
	if err != nil {
		return fmt.Errorf("read config file at write: %w", err)
	}

	_ = os.WriteFile(configFilepath+".BKP", []byte(content), 0600)

	err = os.WriteFile(configFilepath, []byte(config.String()), 0600)
	if err != nil {
		return fmt.Errorf("write config file (backup exists): %w", err)
	}

	_ = os.Remove(configFilepath + ".BKP")
	return nil
}
