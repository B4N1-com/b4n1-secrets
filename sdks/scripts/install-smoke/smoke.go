package main

import (
	"fmt"

	s "github.com/B4N1-com/b4n1-secrets/sdks/go"
)

func main() {
	v, err := s.NewClient().Version()
	if err != nil {
		panic(err)
	}
	if v == "" {
		panic("the installed engine answered an empty version")
	}
	fmt.Println("ok")
}
