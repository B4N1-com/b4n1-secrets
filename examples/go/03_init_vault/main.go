package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	b4n1secrets "github.com/B4N1-com/b4n1-secrets/sdks/go"
)

func main() {
	client := b4n1secrets.NewClient()
	d, _ := os.MkdirTemp("", "vault_")
	out, err := client.Init(d, "testpassphrase123")
	if err != nil { fail(err) }
	fmt.Println("init:", strings.TrimSpace(out))
	_ = filepath.Base(d)
	fmt.Println("OK")
}

func fail(err error) { fmt.Fprintln(os.Stderr, "example failed:", err); os.Exit(1) }
