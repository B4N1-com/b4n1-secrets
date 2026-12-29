package main

import (
	"fmt"
	"os"
	"strings"

	b4n1secrets "github.com/B4N1-com/b4n1-secrets/sdks/go"
)

func main() {
	client := b4n1secrets.NewClient()
	v := strings.TrimSpace(must(client.Version()))
	fmt.Println("version:", v)
	if v == "" { fail(fmt.Errorf("no version")) }
	fmt.Println("OK")
}

func must(s string, err error) string { if err != nil { fail(err) }; return s }
func fail(err error) { fmt.Fprintln(os.Stderr, "example failed:", err); os.Exit(1) }
