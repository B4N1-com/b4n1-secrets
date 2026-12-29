package main

import (
	"fmt"
	"os"
	"strings"

	b4n1secrets "github.com/B4N1-com/b4n1-secrets/sdks/go"
)

func main() {
	out, err := b4n1secrets.Run("--help")
	if err != nil { fail(err) }
	h := strings.TrimSpace(out)
	fmt.Println("help length:", len(h))
	if h == "" { fail(fmt.Errorf("empty help")) }
	fmt.Println("OK")
}

func fail(err error) { fmt.Fprintln(os.Stderr, "example failed:", err); os.Exit(1) }
