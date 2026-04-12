package ssh

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/solerf/gssh/scan"
)

// ssh-keygen -t ed25519 -C "your_email@example.com"
// ssh-keygen -t rsa -b 4096 -C "your_email@example.com"

const (
	Ed25519 = "ed25519"
	Rsa     = "rsa"
)

type IdentityFile = string

func KeyGen(alg string, sshDir string) (IdentityFile, error) {
	var cmdArgs []string
	switch alg {
	case Ed25519:
		cmdArgs = []string{"-t", "ed25519"}
	case Rsa:
		cmdArgs = []string{"-t", "rsa", "-b", "4096"}
	default:
		return "", fmt.Errorf("keygen: unsupported algorithm: %s", alg)
	}

	inKeyName := scan.NewInputNonEmpty("ssh key name").
		AndCondition(func(line string) bool {
			return !strings.Contains(line, "/")
		})
	inEmailComm := scan.NewInput("ssh key email/comment")

	if err := scan.StdIn(inKeyName, inEmailComm); err != nil {
		return "", err
	}

	keyPath := fmt.Sprintf("%s/%s", sshDir, inKeyName.Answer)
	cmdArgs = append(cmdArgs, "-f", keyPath)

	if len(inEmailComm.Answer) > 0 {
		cmdArgs = append(cmdArgs, "-C", inEmailComm.Answer)
	}

	cmd := exec.Command("ssh-keygen", cmdArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("keygen: %w", err)
	}
	return keyPath, nil
}
