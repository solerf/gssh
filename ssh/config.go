package ssh

import (
	"fmt"
	"slices"
	"strings"
)

const (
	hostKey       = "Host"
	ignoreUnknown = "IgnoreUnknown"
	useKeyChain   = "UseKeyChain"
)

type entry struct {
	key   string
	value string
}

type ConfigSection struct {
	entries []entry
}

func NewSection() ConfigSection {
	return ConfigSection{}
}

func (c *ConfigSection) Host() string {
	idx := slices.IndexFunc(c.entries, func(e entry) bool {
		return e.key == hostKey
	})
	if idx != -1 {
		return c.entries[idx].value
	}
	return ""
}

func (c *ConfigSection) isIgnore() bool {
	idx := slices.IndexFunc(c.entries, func(e entry) bool {
		return e.key == ignoreUnknown
	})
	return idx != -1
}

func (c *ConfigSection) Add(key string, value string) {
	c.entries = append(c.entries, entry{
		key:   key,
		value: value,
	})
}

func (c *ConfigSection) String() string {
	if len(c.entries) == 0 {
		return ""
	}

	var sb strings.Builder
	for i := 0; i < len(c.entries); i++ {
		if i > 0 {
			sb.WriteString("\t")
		}
		sb.WriteString(fmt.Sprintf("%s %s\n", c.entries[i].key, c.entries[i].value))
	}
	return sb.String()
}

type Config struct {
	Sections []ConfigSection
}

func (c Config) String() string {
	if len(c.Sections) == 0 {
		return ""
	}

	var sb strings.Builder
	for _, s := range c.Sections {
		sb.WriteString(s.String())
		sb.WriteString("\n")
	}
	return sb.String()[:sb.Len()-1]
}

func (c Config) ContainsHost(host string) bool {
	for _, s := range c.Sections {
		if s.Host() == host {
			return true
		}
	}
	return false
}

func NewConfigWithDefaults() *Config {
	return &Config{
		Sections: []ConfigSection{
			ConfigSection{
				entries: []entry{{key: ignoreUnknown, value: useKeyChain}},
			},
			ConfigSection{
				entries: []entry{
					{key: hostKey, value: "*"},
					{key: "AddKeysToAgent", value: "yes"},
					{key: useKeyChain, value: "yes"},
				},
			},
		},
	}
}
