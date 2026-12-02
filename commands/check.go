package commands

import (
	"errors"
	"fmt"
	"strings"

	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/posener/complete"
	flag "github.com/spf13/pflag"
)

type CheckCommand struct {
	command.Meta
	GlobalFlagCommand
}

func (c *CheckCommand) Name() string {
	return "check"
}

func (c *CheckCommand) Synopsis() string {
	return "Eats one or more lollipops"
}

func (c *CheckCommand) Help() string {
	return command.CommandHelp(c)
}

func (c *CheckCommand) Examples() []command.Example {
	return []command.Example{
		{
			Description: "Check if the procfile is valid",
			Command:     fmt.Sprintf("%s %s", c.AppName(), c.Name()),
		},
	}
}

func (c *CheckCommand) Arguments() []command.Argument {
	args := []command.Argument{}
	return args
}

func (c *CheckCommand) AutocompleteArgs() complete.Predictor {
	return complete.PredictNothing
}

func (c *CheckCommand) FlagSet() *flag.FlagSet {
	f := clientFlagSet(&c.Meta, c.Name())
	c.GlobalFlags(f)
	return f
}

func (c *CheckCommand) AutocompleteFlags() complete.Flags {
	return command.MergeAutocompleteFlags(
		c.Meta.AutocompleteFlags(command.FlagSetClient),
		c.AutocompleteGlobalFlags(),
		complete.Flags{},
	)
}

func (c *CheckCommand) Run(args []string) int {
	return command.Execute(c, args, func(map[string]command.Argument) error {
		return c.execute()
	})
}

func (c *CheckCommand) execute() error {
	entries, err := parseProcfile(c.procfile, c.delimiter, c.strict)
	if err != nil {
		return err
	}

	if len(entries) == 0 {
		return errors.New("No processes defined")
	}

	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name)
	}

	processNames := strings.Join(names[:], ", ")
	c.Ui.Output(fmt.Sprintf("valid procfile detected %v", processNames))

	return nil
}
