package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/afaboi/vulntrace/internal/config"
)

func help(args []string) (string, error) {
	var retString = fmt.Sprintf(`
%s
Usage:
	vulntrace [command] [options]
Available commands:
	help: Show available commands
	version: Show framework version
	modules: List all available modules
	`, config.Banner)
	return retString, nil
}

func version(args []string) (string, error) {
	return fmt.Sprintf("Vulntrace - %s", config.Version), nil
}

func modules(args []string) (string, error) {
	availableModules := map[string]string{
		"XSS":  "Exploiting XSS vulnerabilities",
		"CSRF": "Exploiting CSRF vulnerabilities",
		"IDOR": "Exploiting IDOR vulnerabilities",
	}

	if len(args) == 0 || args[0] == "" {
		var builder strings.Builder

		fmt.Fprintf(&builder, "%sAvailable modules:", config.Banner)

		for key, value := range availableModules {
			fmt.Fprintf(&builder, "\n\t[+] %s -> %s", key, value)
		}

		return builder.String(), nil
	}

	selectedModule := strings.ToUpper(args[0])

	if _, exists := availableModules[selectedModule]; !exists {
		return "", fmt.Errorf("[-] Unknown module %q", selectedModule)
	}

	return fmt.Sprintf("[+] Selected module: %s", selectedModule), nil
}

func drawMenu(extension string) {
	if extension == "full" {
		result, err := commands["help"]([]string{})
		if err == nil {
			fmt.Fprint(os.Stdout, result)
		} else {
			fmt.Fprint(os.Stderr, err)
		}
	}
	if extension == "banner" {
		fmt.Fprint(os.Stdout, config.Banner)
	}
}

func Run(args []string) int {
	if len(os.Args) == 1 {
		drawMenu("full")
		return 0
	}

	cmdInput := CommandInput{
		Command:   os.Args[1],
		Arguments: os.Args[2:],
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
		fmt.Println("[-] Unavailable command.")
		return 1
	}

	return 0
}
