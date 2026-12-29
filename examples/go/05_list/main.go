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
	client.Set(d, "key1", "val1", false)
	client.Set(d, "key2", "val2", false)
	lst, err := client.List(d, false)
	if err != nil { fail(err) }
	lst = strings.TrimSpace(lst)
	fmt.Println("list:", lst[:min(200, len(lst))])
	if !strings.Contains(lst, "key1") && !strings.Contains(lst, "key2") { fail(fmt.Errorf("keys missing")) }
	fmt.Println("OK")
}

func min(a, b int) int { if a < b { return a }; return b }
func fail(err error) { fmt.Fprintln(os.Stderr, "example failed:", err); os.Exit(1) }
