package commands

import (
	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/posener/complete"
	flag "github.com/spf13/pflag"
)

type GlobalFlagCommand struct {
	procfile    string
	delimiter   string
	defaultPort int
	strict      bool
}

// clientFlagSet returns a flag set with the framework-global flags, without
// the -d shorthand of --debug, since -d has always meant --default-port
func clientFlagSet(m *command.Meta, name string) *flag.FlagSet {
	orig := m.FlagSet(name, command.FlagSetClient)

	f := flag.NewFlagSet(name, flag.ContinueOnError)
	f.SetOutput(orig.Output())
	orig.VisitAll(func(fl *flag.Flag) {
		if fl.Name == "debug" {
			fl.Shorthand = ""
		}
		f.AddFlag(fl)
	})

	return f
}

func (c *GlobalFlagCommand) GlobalFlags(f *flag.FlagSet) {
	f.StringVarP(&c.procfile, "procfile", "P", "Procfile", "path to a procfile")
	f.StringVarP(&c.delimiter, "delimiter", "D", ":", "delimiter in use within procfile")
	f.IntVarP(&c.defaultPort, "default-port", "d", 5000, "default port to use")
	f.BoolVarP(&c.strict, "strict", "S", false, "strictly parse the Procfile")
}

func (c *GlobalFlagCommand) AutocompleteGlobalFlags() complete.Flags {
	return complete.Flags{
		"--procfile":     complete.PredictAnything,
		"--delimiter":    complete.PredictAnything,
		"--default-port": complete.PredictAnything,
		"-d":             complete.PredictAnything,
		"--strict":       complete.PredictNothing,
	}
}
