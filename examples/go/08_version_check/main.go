package main

import (
	"fmt"
	"os"
	"strings"

	b4n1secrets "github.com/B4N1-com/b4n1-secrets/sdks/go"
)

func main() {
	client := b4n1secrets.NewClient()
	v, err := client.Version()
	if err != nil { fail(err) }
	v = strings.TrimSpace(v)
	fmt.Println("binary version:", v)
	if v == "" { fail(fmt.Errorf("no version")) }
	fmt.Println("OK")
}

func fail(err error) { fmt.Fprintln(os.Stderr, "example failed:", err); os.Exit(1) }
