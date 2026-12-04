// b4n1-secrets: init a vault, set one secret, read it back. Offline.
//
// The passphrase here is a throwaway for a temp directory: a real vault's
// passphrase belongs to its owner and is never scripted.
//
// Run from the module root: `go run ./examples`.
package main

import (
	"fmt"
	"os"
	"strings"

	b4n1secrets "github.com/B4N1-com/b4n1-secrets/sdks/go"
)

func main() {
	root, err := os.MkdirTemp("", "b4n1secrets-go-")
	if err != nil {
		fail(err)
	}
	defer os.RemoveAll(root)

	client := b4n1secrets.NewClient()
	if _, err := client.Init(root, "example-passphrase"); err != nil {
		fail(fmt.Errorf("init: %w", err))
	}
	if _, err := client.Unlock(root, "example-passphrase"); err != nil {
		fail(fmt.Errorf("unlock: %w", err))
	}
	if _, err := client.Set(root, "GREETING", "hello", false); err != nil {
		fail(fmt.Errorf("set: %w", err))
	}

	value, err := client.Get(root, "GREETING")
	if err != nil {
		fail(fmt.Errorf("get: %w", err))
	}
	if strings.TrimSpace(value) != "hello" {
		fail(fmt.Errorf("get returned %q", value))
	}

	if _, err := client.Close(root); err != nil {
		fail(fmt.Errorf("close: %w", err))
	}

	fmt.Println("b4n1-secrets vault round-trip OK")
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "example failed:", err)
	os.Exit(1)
}
