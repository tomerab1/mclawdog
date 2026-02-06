package main

import (
	"fmt"
	"os"

	"com.tomerab1.mclawdog/cmd/cli/commands"
)

func main() {
	if err := commands.Root().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
