package main

import (
	"os"

	"github.com/afaboi/vulntrace/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
