package cli

type CommandHandler func([]string) (string, error)
type CommandInput struct {
	Command   string
	Arguments []string
}

var commands = map[string]CommandHandler{
	"help":    help,
	"version": version,
	"modules": modules,
}
