package app

import (
	"fmt"
	"io"
	"strings"

	"chapman-tec/internal/model"
)

func loadScenarioArg(fs interface{ Arg(int) string }, stdin io.Reader) (model.Scenario, error) {
	arg := fs.Arg(0)
	if arg == "" {
		return model.Scenario{}, fmt.Errorf("missing scenario file argument (pass a path or '-' for stdin)")
	}
	return model.LoadScenario(arg, stdin)
}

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
