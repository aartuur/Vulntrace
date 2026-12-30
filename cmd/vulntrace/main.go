package main

import (
	"os"

	"github.com/aartuur/Vulntrace/internal/cli"
	"github.com/aartuur/Vulntrace/internal/transport"
)

func main() {
	transport.SimpleGetRequest("http://localhost:8000")
	os.Exit(cli.Run(os.Args[1:]))
}
