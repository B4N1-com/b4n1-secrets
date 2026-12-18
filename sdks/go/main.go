package b4n1secrets

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// binaryPath resolves the engine: B4N1_SECRETS_BIN (or B4N1SECRETS_BIN_PATH)
// wins, then the release asset verified by SHA-256. No bundled bin/ and no PATH
// guessing: an engine nobody verified is not used.
func binaryPath() (string, error) {
	return resolveEngine()
}

func Run(args ...string) (string, error) {
	bin, err := binaryPath()
	if err != nil {
		return "", err
	}
	cmd := exec.Command(bin, args...)
	out, err := cmd.Output()
	return string(out), err
}

// RunWithInput runs one verb with stdin: the passphrase never travels in argv,
// which is world-readable through /proc/<pid>/cmdline.
func RunWithInput(stdin string, args ...string) (string, error) {
	bin, err := binaryPath()
	if err != nil {
		return "", err
	}
	cmd := exec.Command(bin, args...)
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = strings.TrimSpace(stdout.String())
		}
		return stdout.String(), fmt.Errorf("b4n1-secrets %v: %s", err, detail)
	}
	return stdout.String(), nil
}

type Client struct{ Binary string }

func NewClient() *Client {
	bin, _ := binaryPath() // best effort: cada llamada resuelve con su error
	return &Client{Binary: bin}
}
func (c *Client) Version() (string, error) { return Run("--version") }
func (c *Client) List(dir string, meta bool) (string, error) {
	args := []string{"list", dir}
	if meta {
		args = append(args, "--meta")
	}
	return Run(args...)
}
func (c *Client) Get(dir, key string) (string, error) { return Run("get", dir, key) }
func (c *Client) Close(dir string) (string, error)    { return Run("close", dir) }

func (c *Client) Init(dir, passphrase string) (string, error) {
	return RunWithInput(passphrase+"\n", "init", dir)
}

func (c *Client) Unlock(dir, passphrase string) (string, error) {
	return RunWithInput(passphrase+"\n", "unlock", dir)
}

func (c *Client) Set(dir, key, value string, force bool) (string, error) {
	args := []string{"set", dir, key, "--value", value}
	if force {
		args = append(args, "--force")
	}
	return Run(args...)
}

func (c *Client) Remove(dir, key string) (string, error) { return Run("remove", dir, key) }
