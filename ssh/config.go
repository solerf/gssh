package ssh

import (
	"fmt"
	"slices"
	"strings"
)

const (
	hostKey = "Host"
)

type Config struct {
	keys   []string
	values []string
}

func NewConfig(host string) *Config {
	return &Config{
		keys:   []string{hostKey},
		values: []string{host},
	}
}

func (c *Config) Host() string {
	idx := slices.IndexFunc(c.keys, func(k string) bool {
		return k == hostKey
	})

	if idx != -1 {
		return c.values[idx]
	}
	return ""
}

func (c *Config) Add(key string, value string) {
	c.keys = append(c.keys, key)
	c.values = append(c.values, value)
}

func (c *Config) String() string {
	var sb strings.Builder
	for i := 0; i < len(c.keys); i++ {
		if i > 0 {
			sb.WriteString("\t")
		}
		sb.WriteString(fmt.Sprintf("%s %s\n", c.keys[i], c.values[i]))
	}
	return sb.String()
}

type Configs []Config

func (cc Configs) String() string {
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

func newConfig() Config {
	return Config{
		keys:   make([]string, 0, 5),
		values: make([]string, 0, 5),
	}
}
