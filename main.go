// chapman-tec is a Chapman-layer ionospheric electron density and vertical
// TEC calculator.  The program is a thin dispatcher: all of the physics
// lives in internal/chapman, internal/tec and internal/model.
package main

import (
	"os"

	"chapman-tec/internal/app"
)

func main() {
	os.Exit(app.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
