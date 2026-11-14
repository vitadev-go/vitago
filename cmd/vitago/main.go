package main

import (
	"fmt"
	"os"

	"github.com/vitadev-go/vitago/internal/cli"
)

func main() {
	if err := cli.Run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "vitago:", err)
		os.Exit(1)
	}
}
