package commands

import (
	"errors"
	"fmt"

	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/posener/complete"
	flag "github.com/spf13/pflag"
)

type ListCommand struct {
	command.Meta
	GlobalFlagCommand
}

func (c *ListCommand) Name() string {
	return "list"
}

func (c *ListCommand) Synopsis() string {
	return "Eats one or more lollipops"
}

func (c *ListCommand) Help() string {
	return command.CommandHelp(c)
}

func (c *ListCommand) Examples() []command.Example {
	return []command.Example{
		{
			Description: "Command",
			Command:     fmt.Sprintf("%s %s", c.AppName(), c.Name()),
		},
	}
}

func (c *ListCommand) Arguments() []command.Argument {
	args := []command.Argument{}
	return args
}

func (c *ListCommand) AutocompleteArgs() complete.Predictor {
	return complete.PredictNothing
}

func (c *ListCommand) FlagSet() *flag.FlagSet {
	f := clientFlagSet(&c.Meta, c.Name())
	c.GlobalFlags(f)
	return f
}

func (c *ListCommand) AutocompleteFlags() complete.Flags {
	return command.MergeAutocompleteFlags(
		c.Meta.AutocompleteFlags(command.FlagSetClient),
		c.AutocompleteGlobalFlags(),
		complete.Flags{},
	)
}

func (c *ListCommand) Run(args []string) int {
	return command.Execute(c, args, func(map[string]command.Argument) error {
		return c.execute()
	})
}

func (c *ListCommand) execute() error {
	entries, err := parseProcfile(c.procfile, c.delimiter, c.strict)
	if err != nil {
		return err
	}

	if len(entries) == 0 {
		return errors.New("No processes defined")
	}

	for _, entry := range entries {
		c.Ui.Output(entry.Name)
	}

	return nil
}
