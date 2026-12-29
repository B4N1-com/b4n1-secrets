package main

import (
	"fmt"
	"os"
	"strings"

	b4n1secrets "github.com/B4N1-com/b4n1-secrets/sdks/go"
)

func main() {
	client := b4n1secrets.NewClient()
	d, _ := os.MkdirTemp("", "vault_")
	client.Init(d, "testpassphrase123")
	client.Unlock(d, "testpassphrase123")
	client.Set(d, "to_remove", "value", false)
	out, err := client.Remove(d, "to_remove")
	if err != nil { fail(err) }
	fmt.Println("remove:", strings.TrimSpace(out))
	fmt.Println("OK")
}

func fail(err error) { fmt.Fprintln(os.Stderr, "example failed:", err); os.Exit(1) }
