package cli

import (
	"fmt"
	"os"
)

func Run(args []string) int {
	if len(args) == 0 {
		drawMenu("full")
		return 0
	}

	cmdInput := CommandInput{
		Command:   args[0],
		Arguments: args[1:],
	}

	handler, exists := commands[cmdInput.Command]
	if exists {
		result, err := handler(cmdInput.Arguments)
		if err == nil {
			fmt.Fprintln(os.Stdout, result)
		} else {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	} else {
		fmt.Fprint(os.Stderr, "[-] Unavailable command.")
		return 1
	}

	return 0
}
