package app

import (
	"fmt"
	"io"

	"chapman-tec/internal/model"
)

func runValidate(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := newFlagSet("validate", stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	s, err := loadScenarioArg(fs, stdin)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	if err := model.ValidateScenario(s); err != nil {
		fmt.Fprintln(stderr, "invalid scenario:", err)
		return 1
	}
	fmt.Fprintf(stdout, "valid scenario: %s\n", s.Summary())
	return 0
}
