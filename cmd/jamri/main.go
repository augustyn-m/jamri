package main

import (
	"fmt"
	"os"

	"github.com/augustyn-m/jamri/internal/cli"
)

func main() {
	if err := cli.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "jamri:", err)
		os.Exit(1)
	}
}
