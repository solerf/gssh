package ssh

import (
	"fmt"
	"slices"
	"strings"
)

const (
	hostKey = "Host"
)

type entry struct {
	key   string
	value string
}

type Config struct {
	entries []entry
}

func NewConfig(host string) *Config {
	return &Config{
		entries: []entry{
			{
				key:   hostKey,
				value: host,
			},
		},
	}
}

func (c *Config) Host() string {
	idx := slices.IndexFunc(c.entries, func(e entry) bool {
		return e.key == hostKey
	})
	if idx != -1 {
		return c.entries[idx].value
	}
	return ""
}

func (c *Config) Add(key string, value string) {
	c.entries = append(c.entries, entry{
		key:   key,
		value: value,
	})
}

func (c *Config) String() string {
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

type Configs []Config

func (cc Configs) String() string {
	if len(cc) == 0 {
		return ""
	}

	var sb strings.Builder
	for i := 0; i < len(cc); i++ {
		sb.WriteString((cc)[i].String())
		sb.WriteString("\n")
	}
	return sb.String()[:sb.Len()-1]
}

func (cc Configs) ContainsHost(host string) bool {
	for i := 0; i < len(cc); i++ {
		if cc[i].Host() == host {
			return true
		}
	}
	return false
}

func emptyConfig() Config {
	return Config{
		entries: make([]entry, 0, 5),
	}
}
