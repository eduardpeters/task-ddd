package cli

import (
	"fmt"
	"io"
	"strings"
)

const (
	SUCCESS       = 0
	RUNTIME_ERROR = 1
	USER_ERROR    = 2
)

type Command interface {
	name() string
	run(out io.Writer, args []string) int
}

type CLI struct {
	out      io.Writer
	commands map[string]Command
}

func New(out io.Writer, cmds ...Command) *CLI {
	commands := make(map[string]Command, len(cmds))
	for _, cmd := range cmds {
		if _, dup := commands[cmd.name()]; dup {
			panic(("cli: duplicate command: " + cmd.name()))
		}
		commands[cmd.name()] = cmd
	}
	return &CLI{out, commands}
}

func (c *CLI) Run(args []string) int {
	if len(args) == 0 {
		commandNames := []string{}
		for name := range c.commands {
			c.writeOutput(name)
			commandNames = append(commandNames, name)
		}
		c.writeOutput(fmt.Sprintf("Usage: [%s] [flags]\n", strings.Join(commandNames, "|")))
		return USER_ERROR
	}

	cmd, ok := c.commands[args[0]]
	if !ok {
		c.writeOutput(fmt.Sprintf("unknown command: %q\n", args[0]))
		return USER_ERROR
	}

	return cmd.run(c.out, args[1:])
}

func writeOutput(out io.Writer, s string) {
	out.Write([]byte(s))
}

func (c *CLI) writeOutput(s string) {
	writeOutput(c.out, s)
}
