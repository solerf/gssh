package ssh

import (
	"testing"
)

func Test_Config_String(t *testing.T) {
	c, _ := FindConfig("./testdata/fake_config", "A")

	expected := `Host A
	HostName github-A.com
	User git_A
	IdentityFile ~/.ssh/id_rsa_A
`

	if expected != c.String() {
		t.Errorf("Config String \nexpected:\n%s\ngot:\n%s", expected, c.String())
	}
}

func Test_Config_With_Defaults_String(t *testing.T) {
	c, _ := FindConfig("./testdata/fake_with_default", "A")

	expected := `Host A
	HostName github-A.com
	User git_A
	IdentityFile ~/.ssh/id_rsa_A
`

	if expected != c.String() {
		t.Errorf("Config String \nexpected:\n%s\ngot:\n%s", expected, c.String())
	}
}
