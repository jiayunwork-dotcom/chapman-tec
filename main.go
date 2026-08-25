package main

import (
	"fmt"
	"net/http"
	"os"

	"chapman-tec/internal/app"
	"chapman-tec/internal/server"
)

func main() {
	args := os.Args[1:]
	if len(args) > 0 && (args[0] == "-http" || args[0] == "--http") {
		addr := ":8080"
		if len(args) > 1 {
			addr = args[1]
		}
		fmt.Printf("chapman-tec HTTP service on %s (POST /api/profile)\n", addr)
		if err := server.ListenAndServe(addr); err != nil && err != http.ErrServerClosed {
			fmt.Fprintln(os.Stderr, "chapman-tec:", err)
			os.Exit(1)
		}
		return
	}
	os.Exit(app.Run(args, os.Stdin, os.Stdout, os.Stderr))
}
