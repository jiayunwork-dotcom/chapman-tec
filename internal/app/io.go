package app

import (
	"fmt"
	"io"
	"strings"

	"chapman-tec/internal/model"
)

// loadScenarioArg resolves the positional scenario argument of a
// subcommand: a file path, or "-" to read JSON from stdin.  A missing
// argument is an error, not a silent default, so `profile` alone fails
// with a clear message.
func loadScenarioArg(fs interface{ Arg(int) string }, stdin io.Reader) (model.Scenario, error) {
	arg := fs.Arg(0)
	if arg == "" {
		return model.Scenario{}, fmt.Errorf("missing scenario file argument (pass a path or '-' for stdin)")
	}
	return model.LoadScenario(arg, stdin)
}

// normalizeArgs reorders subcommand arguments so flag tokens (in -flag=value
// form, or bare boolean flags) come first and positional arguments last.
// Go's flag package stops parsing at the first positional argument; without
// this reordering `sample file.json -steps=5` would silently ignore -steps.
func normalizeArgs(args []string) []string {
	var flags, positional []string
	for _, a := range args {
		if a == "-" {
			positional = append(positional, a)
			continue
		}
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
			continue
		}
		positional = append(positional, a)
	}
	return append(flags, positional...)
}
