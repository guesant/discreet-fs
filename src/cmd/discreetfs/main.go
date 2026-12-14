package main

import (
	"os"

	"github.com/guesant/discreet-fs/src/internal/bootstrap"
)

func main() {
	os.Exit(bootstrap.Execute(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
