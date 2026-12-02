package commands

import (
	"errors"
	"fmt"
	"procfile-util/procfile"

	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/posener/complete"
	flag "github.com/spf13/pflag"
)

type ExpandCommand struct {
	command.Meta
	GlobalFlagCommand

	allowGetenv bool
	envPath     string
	processType string
}

func (c *ExpandCommand) Name() string {
	return "expand"
}

func (c *ExpandCommand) Synopsis() string {
	return "Eats one or more lollipops"
}

func (c *ExpandCommand) Help() string {
	return command.CommandHelp(c)
}

func (c *ExpandCommand) Examples() []command.Example {
	return []command.Example{
		{
			Description: "Command",
			Command:     fmt.Sprintf("%s %s", c.AppName(), c.Name()),
		},
	}
}

func (c *ExpandCommand) Arguments() []command.Argument {
	args := []command.Argument{}
	return args
}

func (c *ExpandCommand) AutocompleteArgs() complete.Predictor {
	return complete.PredictNothing
}

func (c *ExpandCommand) FlagSet() *flag.FlagSet {
	f := clientFlagSet(&c.Meta, c.Name())
	f.BoolVarP(&c.allowGetenv, "allow-getenv", "a", false, "allow the use of the existing env when expanding commands")
	f.StringVarP(&c.envPath, "env-file", "e", "", "path to a dotenv file")
	f.StringVarP(&c.processType, "process-type", "p", "", "name of process to expand")

	c.GlobalFlags(f)
	return f
}

func (c *ExpandCommand) AutocompleteFlags() complete.Flags {
	return command.MergeAutocompleteFlags(
		c.Meta.AutocompleteFlags(command.FlagSetClient),
		c.AutocompleteGlobalFlags(),
		complete.Flags{
			"--allow-getenv": complete.PredictNothing,
			"--env-path":     complete.PredictFiles("*"),
			"--process-type": complete.PredictAnything,
		},
	)
}

func (c *ExpandCommand) Run(args []string) int {
	return command.Execute(c, args, func(map[string]command.Argument) error {
		return c.execute()
	})
}

func (c *ExpandCommand) execute() error {
	entries, err := parseProcfile(c.procfile, c.delimiter, c.strict)
	if err != nil {
		return err
	}

	if len(entries) == 0 {
		return errors.New("No processes defined")
	}

	hasErrors := false
	var expandedEntries []procfile.ProcfileEntry
	for _, entry := range entries {
		command, err := expandEnv(entry, c.envPath, c.allowGetenv, c.defaultPort)
		if err != nil {
			c.Ui.Error(fmt.Sprintf("error processing command: %s", err))
			hasErrors = true
		}

		entry.Command = command
		expandedEntries = append(expandedEntries, entry)
	}

	if hasErrors {
		return &command.ExitStatus{Code: 1}
	}

	for _, entry := range expandedEntries {
		if c.processType == "" || c.processType == entry.Name {
			c.Ui.Output(fmt.Sprintf("%v%v %v", entry.Name, c.delimiter, entry.Command))
		}
	}

	return nil
}
