package main

import (
	"context"
	"os"
	"strings"

	"procfile-util/commands"

	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/mitchellh/cli"
	flag "github.com/spf13/pflag"
)

// The name of the cli tool
var AppName = "procfile-util"

// Holds the version
var Version string

func main() {
	os.Exit(Run(os.Args[1:]))
}

// Executes the specified subcommand
func Run(args []string) int {
	ctx := context.Background()
	return command.Main(ctx, AppName, Version, rewriteDefaultPortShorthand(ctx, args), Commands,
		command.WithUi(func(u cli.Ui) cli.Ui {
			return command.HumanZerologUiWithFields(u, make(map[string]interface{}, 0))
		}),
	)
}

// rewriteDefaultPortShorthand keeps -d meaning --default-port. The cli
// framework scans args for its own flags before running a command, and reads
// -d as --debug and any value that looks like a flag, such as the `-dfoo` in
// `set -c -dfoo`, as a flag. So every flag of the command that takes a value
// is rewritten to the `--name=value` form, which the scan skips.
func rewriteDefaultPortShorthand(ctx context.Context, args []string) []string {
	factories := Commands(ctx, command.Meta{})
	index := -1
	var flags *flag.FlagSet
	for i, arg := range args {
		if arg == "--" {
			return args
		}

		factory, ok := factories[arg]
		if !ok {
			continue
		}

		cmd, err := factory()
		if err != nil {
			return args
		}

		fs, ok := cmd.(interface{ FlagSet() *flag.FlagSet })
		if !ok {
			return args
		}

		index = i
		flags = fs.FlagSet()
		break
	}

	if index == -1 {
		return args
	}

	result := append([]string{}, args[:index+1]...)
	for i := index + 1; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			return append(result, args[i:]...)
		}

		if !strings.HasPrefix(arg, "-") || arg == "-" {
			result = append(result, arg)
			continue
		}

		var rewritten []string
		var pending *flag.Flag
		if strings.HasPrefix(arg, "--") {
			rewritten, pending = rewriteLongFlag(arg, flags)
		} else {
			rewritten, pending = rewriteShorthandCluster(arg, flags)
		}
		result = append(result, rewritten...)

		if pending != nil {
			if i+1 < len(args) {
				i++
				result = append(result, "--"+pending.Name+"="+args[i])
			} else {
				result = append(result, "--"+pending.Name)
			}
		}
	}

	return result
}

// rewriteLongFlag returns a long flag unchanged, or the flag that takes the
// next arg as its value
func rewriteLongFlag(arg string, flags *flag.FlagSet) ([]string, *flag.Flag) {
	name, _, hasValue := strings.Cut(arg[2:], "=")
	if f := flags.Lookup(name); f != nil && takesValue(f) && !hasValue {
		return nil, f
	}
	return []string{arg}, nil
}

// rewriteShorthandCluster rewrites the flag that takes a value in a cluster
// of short flags to its long form, and returns that flag when its value is
// the next arg
func rewriteShorthandCluster(arg string, flags *flag.FlagSet) ([]string, *flag.Flag) {
	for j := 1; j < len(arg); j++ {
		f := flags.ShorthandLookup(arg[j : j+1])
		if f == nil {
			return []string{arg}, nil
		}

		if !takesValue(f) {
			continue
		}

		result := []string{}
		if j > 1 {
			result = append(result, arg[:j])
		}

		rest := arg[j+1:]
		if rest == "" {
			return result, f
		}
		return append(result, "--"+f.Name+"="+strings.TrimPrefix(rest, "=")), nil
	}

	return []string{arg}, nil
}

// takesValue reports whether a flag requires a value
func takesValue(f *flag.Flag) bool {
	return f.NoOptDefVal == ""
}

// Returns a list of implemented commands
func Commands(ctx context.Context, meta command.Meta) map[string]cli.CommandFactory {
	return map[string]cli.CommandFactory{
		"check": func() (cli.Command, error) {
			return &commands.CheckCommand{Meta: meta}, nil
		},
		"delete": func() (cli.Command, error) {
			return &commands.DeleteCommand{Meta: meta}, nil
		},
		"exists": func() (cli.Command, error) {
			return &commands.ExistsCommand{Meta: meta}, nil
		},
		"expand": func() (cli.Command, error) {
			return &commands.ExpandCommand{Meta: meta}, nil
		},
		"export": func() (cli.Command, error) {
			return &commands.ExportCommand{Meta: meta}, nil
		},
		"list": func() (cli.Command, error) {
			return &commands.ListCommand{Meta: meta}, nil
		},
		"set": func() (cli.Command, error) {
			return &commands.SetCommand{Meta: meta}, nil
		},
		"show": func() (cli.Command, error) {
			return &commands.ShowCommand{Meta: meta}, nil
		},
		"version": func() (cli.Command, error) {
			return &command.VersionCommand{Meta: meta}, nil
		},
	}
}
