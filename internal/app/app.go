package app

import (
	"flag"
	"fmt"
	"io"
)

const Version = "chapman-tec 1.0.0"

func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 2
	}
	switch args[0] {
	case "profile":
		return runProfile(args[1:], stdin, stdout, stderr)
	case "sample":
		return runSample(args[1:], stdin, stdout, stderr)
	case "validate":
		return runValidate(args[1:], stdin, stdout, stderr)
	case "compare":
		return runCompare(args[1:], stdin, stdout, stderr)
	case "version":
		fmt.Fprintln(stdout, Version)
		return 0
	case "help", "-h", "--help":
		usage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n", args[0])
		usage(stderr)
		return 2
	}
}

func usage(w io.Writer) {
	fmt.Fprint(w, `chapman-tec — Chapman-layer electron density and vertical TEC calculator

Usage:
  chapman-tec profile <file.json|->
      Solve a scenario: print peak location, Ne(hm) and vertical TEC.
  chapman-tec sample <file.json|-> [-from=km] [-to=km] [-steps=n] [-normalize]
      Print the Ne(h) profile as a table (-normalize prints Ne/Nm).
      Flags use the -key=value form and may appear before or after the file.
  chapman-tec validate <file.json|->
      Check the scenario parameters and print a confirmation.
  chapman-tec compare <file.json|->
      Verify the four cross-rules (double Nm / double H / raise hm / tilt chi).
  chapman-tec version
  chapman-tec help

Scenario JSON fields:
  nm         peak electron density (m^-3), required
  hm_km      peak altitude (km), required
  h_km       scale height (km), required
  chi_deg    solar zenith angle in degrees, default 0
  ground_km  ground altitude, default 0
  top_km     integration ceiling, default 1000
  tolerance  integral convergence tolerance, default 1e-4
  max_depth  refinement doublings, default 24
  min_segments initial Simpson segments, default 8

Examples:
  chapman-tec profile example/noon-f2.json
  chapman-tec sample example/noon-f2.json -steps 21
  echo '{"nm":0,"hm_km":300,"h_km":70}' | chapman-tec profile -
`)
}

func newFlagSet(name string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	return fs
}
