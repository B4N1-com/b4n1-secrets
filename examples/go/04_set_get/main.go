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
	out, err := client.Set(d, "mykey", "myvalue", false)
	if err != nil { fail(err) }
	fmt.Println("set:", strings.TrimSpace(out))
	val, err := client.Get(d, "mykey")
	if err != nil { fail(err) }
	val = strings.TrimSpace(val)
	fmt.Println("get:", val)
	if !strings.Contains(val, "myvalue") { fail(fmt.Errorf("value mismatch")) }
	fmt.Println("OK")
}

func fail(err error) { fmt.Fprintln(os.Stderr, "example failed:", err); os.Exit(1) }
