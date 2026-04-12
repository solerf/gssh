package ssh

import (
	"errors"
	"testing"
)

func Test_LoadConfig(t *testing.T) {
	configs, err := LoadConfig("./testdata/fake_config")

	if err != nil {
		t.Error("LoadConfig failed with unexpected error:", err)
	}

	if len(configs) != 3 {
		t.Errorf("LoadConfig expected 3 configs, got %d", len(configs))
	}
}

func Test_LoadConfig_File_Not_Found(t *testing.T) {
	_, err := LoadConfig("./testdata/fake_configx")
	if err == nil || !errors.Is(err, ErrSshConfigNotFound) {
		t.Errorf("LoadConfig expected to fail with ErrSshConfigOpen, got `%s`", err)
	}
}

func Test_FindConfig(t *testing.T) {
	config, err := FindConfig("./testdata/fake_config", "B")

	if err != nil {
		t.Error("FindConfig failed with unexpected error:", err)
	}

	if config == nil {
		t.Fatalf("FindConfig no config found")
	}

	if config.Host() != "B" {
		t.Errorf("FindConfig config expected `host` B got `%s`", config.Host())
	}
}

func Test_FindConfig_Config_Not_Found(t *testing.T) {
	_, err := FindConfig("./testdata/fake_config", "X")

	if err == nil || !errors.Is(err, ErrSshConfigNotFound) {
		t.Errorf("ShowAll expected to fail with ErrSshConfigNotFound, got `%s`", err)
	}
}
