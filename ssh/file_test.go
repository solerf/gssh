package ssh

import (
	"errors"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func Test_LoadConfig(t *testing.T) {
	config, err := LoadConfig("./testdata/fake_config")

	if err != nil {
		t.Error("LoadConfig failed with unexpected error:", err)
	}

	if len(config.Sections) != 3 {
		t.Errorf("LoadConfig expected 3 configs, got %d", len(config.Sections))
	}
}

func Test_LoadConfig_With_Default(t *testing.T) {
	config, err := LoadConfig("./testdata/fake_with_default")

	if err != nil {
		t.Error("LoadConfig failed with unexpected error:", err)
	}

	if len(config.Sections) != 3 {
		t.Errorf("LoadConfig expected 3 configs, got %d", len(config.Sections))
	}
}

func Test_LoadConfig_File_Not_Found(t *testing.T) {
	_, err := LoadConfig("./testdata/fake_configx")
	if err == nil || !errors.Is(err, ErrSSHConfigNotFound) {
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

	if err == nil || !errors.Is(err, ErrSSHConfigNotFound) {
		t.Errorf("ShowAll expected to fail with ErrSshConfigNotFound, got `%s`", err)
	}
}

func Test_WriteConfig_New_Config(t *testing.T) {
	tempDir := t.TempDir()
	dir := filepath.Join(tempDir, "gssh_test", strconv.Itoa(rand.Int()))
	_ = os.MkdirAll(dir, 0755)

	file := filepath.Join(dir, "config")

	err := Write(file, NewConfigWithDefaults())
	if err != nil {
		t.Fatalf("WriteConfig error writing: %s", err)
	}

	_, err = os.Stat(file)
	if err != nil {
		t.Fatalf("WriteConfig file not wrote: %s", err)
	}
}
