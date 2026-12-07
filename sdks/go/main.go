package b4n1secrets

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func binaryPath() string {
	if p := os.Getenv("B4N1SECRETS_BIN_PATH"); p != "" {
		return p
	}
	name := "b4n1secrets-linux-amd64"
	switch runtime.GOOS {
	case "darwin":
		if runtime.GOARCH == "arm64" {
			name = "b4n1secrets-macos-arm64"
		} else {
			name = "b4n1secrets-macos-x64"
		}
	case "windows":
		name = "b4n1secrets-windows-amd64.exe"
	case "linux":
		if runtime.GOARCH == "arm64" {
			name = "b4n1secrets-linux-arm64"
		}
	}
	// Next to THIS PACKAGE, not next to the caller's working directory: a
	// relative "bin/..." was only found by the SDK's own tests (which cd into
	// sdks/go) and fell through to PATH for every real consumer (same bug the
	// install smoke found in b4n1-notary, 2026-12-05).
	if _, file, _, ok := runtime.Caller(0); ok {
		bundled := filepath.Join(filepath.Dir(file), "bin", name)
		if _, err := os.Stat(bundled); err == nil {
			return bundled
		}
	}
	return "b4n1secrets"
}

func Run(args ...string) (string, error) {
	cmd := exec.Command(binaryPath(), args...)
	out, err := cmd.Output()
	return string(out), err
}

// RunWithInput runs one verb with stdin: the passphrase never travels in argv,
// which is world-readable through /proc/<pid>/cmdline.
func RunWithInput(stdin string, args ...string) (string, error) {
	cmd := exec.Command(binaryPath(), args...)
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

func NewClient() *Client { return &Client{Binary: binaryPath()} }
func (c *Client) Version() (string, error) { return Run("--version") }
func (c *Client) List(dir string, meta bool) (string, error) {
	args := []string{"list", dir}
	if meta {
		args = append(args, "--meta")
	}
	return Run(args...)
}
func (c *Client) Get(dir, key string) (string, error) { return Run("get", dir, key) }
func (c *Client) Close(dir string) (string, error) { return Run("close", dir) }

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