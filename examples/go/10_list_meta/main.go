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
	client.Set(d, "meta_key", "metaval", false)
	lst, err := client.List(d, true)
	if err != nil { fail(err) }
	lst = strings.TrimSpace(lst)
	fmt.Println("list meta:", lst[:min(200, len(lst))])
	fmt.Println("OK")
}

func min(a, b int) int { if a < b { return a }; return b }
func fail(err error) { fmt.Fprintln(os.Stderr, "example failed:", err); os.Exit(1) }
