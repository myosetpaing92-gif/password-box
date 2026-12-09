package main

import (
	"os"

	"github.com/myosetpaing92-gif/password-box/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
