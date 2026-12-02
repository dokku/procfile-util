package commands

import (
	"errors"
	"fmt"
	"procfile-util/procfile"

	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/posener/complete"
	flag "github.com/spf13/pflag"
)

type DeleteCommand struct {
	command.Meta
	GlobalFlagCommand

	processType string
	stdout      bool
	writePath   string
}

func (c *DeleteCommand) Name() string {
	return "delete"
}

func (c *DeleteCommand) Synopsis() string {
	return "Eats one or more lollipops"
}

func (c *DeleteCommand) Help() string {
	return command.CommandHelp(c)
}

func (c *DeleteCommand) Examples() []command.Example {
	return []command.Example{
		{
			Description: "Command",
			Command:     fmt.Sprintf("%s %s", c.AppName(), c.Name()),
		},
	}
}

func (c *DeleteCommand) Arguments() []command.Argument {
	args := []command.Argument{}
	return args
}

func (c *DeleteCommand) AutocompleteArgs() complete.Predictor {
	return complete.PredictNothing
}

func (c *DeleteCommand) FlagSet() *flag.FlagSet {
	f := clientFlagSet(&c.Meta, c.Name())
	// required?
	f.StringVarP(&c.processType, "process-type", "p", "", "name of process to delete")
	f.BoolVarP(&c.stdout, "stdout", "s", false, "write output to stdout")
	f.StringVarP(&c.writePath, "write-path", "w", "", "path to Procfile to write to")
	c.GlobalFlags(f)
	return f
}

func (c *DeleteCommand) AutocompleteFlags() complete.Flags {
	return command.MergeAutocompleteFlags(
		c.Meta.AutocompleteFlags(command.FlagSetClient),
		c.AutocompleteGlobalFlags(),
		complete.Flags{
			"--process-type": complete.PredictAnything,
			"--stdout":       complete.PredictNothing,
			"--write-path":   complete.PredictAnything,
		},
	)
}

func (c *DeleteCommand) Run(args []string) int {
	return command.Execute(c, args, func(map[string]command.Argument) error {
		return c.execute()
	})
}

func (c *DeleteCommand) execute() error {
	entries, err := parseProcfile(c.procfile, c.delimiter, c.strict)
	if err != nil {
		return err
	}

	if len(entries) == 0 {
		return errors.New("No processes defined")
	}

	var validEntries []procfile.ProcfileEntry
	for _, entry := range entries {
		if c.processType == entry.Name {
			continue
		}
		validEntries = append(validEntries, entry)
	}

	if err := procfile.OutputProcfile(c.procfile, c.writePath, c.delimiter, c.stdout, validEntries); err != nil {
		return err
	}

	return nil
}
