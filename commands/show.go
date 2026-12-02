package commands

import (
	"errors"
	"fmt"
	"procfile-util/procfile"

	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/posener/complete"
	flag "github.com/spf13/pflag"
)

type ShowCommand struct {
	command.Meta
	GlobalFlagCommand

	allowGetenv bool
	envPath     string
	processType string
}

func (c *ShowCommand) Name() string {
	return "show"
}

func (c *ShowCommand) Synopsis() string {
	return "Eats one or more lollipops"
}

func (c *ShowCommand) Help() string {
	return command.CommandHelp(c)
}

func (c *ShowCommand) Examples() []command.Example {
	return []command.Example{
		{
			Description: "Command",
			Command:     fmt.Sprintf("%s %s", c.AppName(), c.Name()),
		},
	}
}

func (c *ShowCommand) Arguments() []command.Argument {
	args := []command.Argument{}
	return args
}

func (c *ShowCommand) AutocompleteArgs() complete.Predictor {
	return complete.PredictNothing
}

func (c *ShowCommand) FlagSet() *flag.FlagSet {
	f := clientFlagSet(&c.Meta, c.Name())
	f.BoolVarP(&c.allowGetenv, "allow-getenv", "a", false, "allow the use of the existing env when expanding commands")
	f.StringVarP(&c.envPath, "env-file", "e", "", "path to a dotenv file")
	// required?
	f.StringVarP(&c.processType, "process-type", "p", "", "name of process to show")

	c.GlobalFlags(f)
	return f
}

func (c *ShowCommand) AutocompleteFlags() complete.Flags {
	return command.MergeAutocompleteFlags(
		c.Meta.AutocompleteFlags(command.FlagSetClient),
		c.AutocompleteGlobalFlags(),
		complete.Flags{
			"--allow-getenv": complete.PredictNothing,
			"--env-file":     complete.PredictFiles("*"),
			"--process-type": complete.PredictAnything,
		},
	)
}

func (c *ShowCommand) Run(args []string) int {
	return command.Execute(c, args, func(map[string]command.Argument) error {
		return c.execute()
	})
}

func (c *ShowCommand) execute() error {
	entries, err := parseProcfile(c.procfile, c.delimiter, c.strict)
	if err != nil {
		return err
	}

	if len(entries) == 0 {
		return errors.New("No processes defined")
	}

	var foundEntry procfile.ProcfileEntry
	for _, entry := range entries {
		if c.processType == entry.Name {
			foundEntry = entry
			break
		}
	}

	if foundEntry == (procfile.ProcfileEntry{}) {
		return errors.New("No matching process entry found")
	}

	command, err := expandEnv(foundEntry, c.envPath, c.allowGetenv, c.defaultPort)
	if err != nil {
		return fmt.Errorf("Error processing command: %s", err)
	}

	c.Ui.Output(command)

	return nil
}
