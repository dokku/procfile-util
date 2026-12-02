package commands

import (
	"errors"
	"fmt"

	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/posener/complete"
	flag "github.com/spf13/pflag"
)

type ExistsCommand struct {
	command.Meta
	GlobalFlagCommand

	processType string
}

func (c *ExistsCommand) Name() string {
	return "exists"
}

func (c *ExistsCommand) Synopsis() string {
	return "Eats one or more lollipops"
}

func (c *ExistsCommand) Help() string {
	return command.CommandHelp(c)
}

func (c *ExistsCommand) Examples() []command.Example {
	return []command.Example{
		{
			Description: "Command",
			Command:     fmt.Sprintf("%s %s", c.AppName(), c.Name()),
		},
	}
}

func (c *ExistsCommand) Arguments() []command.Argument {
	args := []command.Argument{}
	return args
}

func (c *ExistsCommand) AutocompleteArgs() complete.Predictor {
	return complete.PredictNothing
}

func (c *ExistsCommand) FlagSet() *flag.FlagSet {
	f := clientFlagSet(&c.Meta, c.Name())
	// required?
	f.StringVarP(&c.processType, "process-type", "p", "", "name of process to delete")
	c.GlobalFlags(f)
	return f
}

func (c *ExistsCommand) AutocompleteFlags() complete.Flags {
	return command.MergeAutocompleteFlags(
		c.Meta.AutocompleteFlags(command.FlagSetClient),
		c.AutocompleteGlobalFlags(),
		complete.Flags{
			"--process-type": complete.PredictAnything,
		},
	)
}

func (c *ExistsCommand) Run(args []string) int {
	return command.Execute(c, args, func(map[string]command.Argument) error {
		return c.execute()
	})
}

func (c *ExistsCommand) execute() error {
	entries, err := parseProcfile(c.procfile, c.delimiter, c.strict)
	if err != nil {
		return err
	}

	if len(entries) == 0 {
		return errors.New("No processes defined")
	}

	for _, entry := range entries {
		if c.processType == entry.Name {
			return nil
		}
	}

	return errors.New("No matching process entry found")
}
