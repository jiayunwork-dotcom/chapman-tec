package app

import (
	"fmt"
	"io"

	"chapman-tec/internal/model"
)

// runValidate implements `chapman-tec validate <file>`.  It checks every
// parameter rule without running an integration: Nm and H must be positive,
// the peak must sit above the ground, the zenith angle must be a daytime
// angle and the ceiling must be above the ground.  The same validator backs
// the other subcommands, so a scenario that passes here will also solve.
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
